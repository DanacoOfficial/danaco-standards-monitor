// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Command danaco-standards-monitor checks activities and objects against Danaco standards.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/evaluation"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/register"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/all"
)

const EnvMode = "DANACO_STANDARDS_MONITOR_MODE"

// Set at build time with -ldflags -X.
var (
	Version = "dev"
	Commit  = ""
	Built   = ""
)

const usage = `Użycie:
  danaco-standards-monitor check --event <plik|-> [--manifest <ścieżka>] [--enforce]
  danaco-standards-monitor scan <project|temporary|remote> <ścieżka> --manifest <ścieżka> [--format json|text]
  danaco-standards-monitor modules [--json]
  danaco-standards-monitor manifest validate <ścieżka>
  danaco-standards-monitor manifest schema
  danaco-standards-monitor version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	switch args[0] {
	case "check":
		return check(args[1:], stdin, stdout, stderr)
	case "scan":
		return scan(args[1:], stdout, stderr)
	case "modules":
		return listModules(args[1:], stdout, stderr)
	case "manifest":
		return manifestCommand(args[1:], stdout, stderr)
	case "version":
		fmt.Fprintf(stdout, "danaco-standards-monitor %s %s %s\n", Version, Commit, Built)
		return 0
	}
	fmt.Fprintf(stderr, "nieznane polecenie %q\n%s", args[0], usage)
	return verdict.ExitError
}

func check(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	eventPath := flags.String("event", "", "plik zdarzenia dsm.event/1 albo - dla standardowego wejścia")
	manifestPath := flags.String("manifest", "", "ścieżka manifestu serwera")
	enforce := flags.Bool("enforce", false, "punkt egzekucji: brak manifestu oznacza blokadę")
	if err := flags.Parse(args); err != nil || *eventPath == "" {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv(EnvMode))) {
	case "off":
		fmt.Fprintln(stdout, `{"schema":"dsm.verdict/1","decision":"allow","findings":[]}`)
		return 0
	case "observe":
		*enforce = false
	case "enforce":
		*enforce = true
	}
	ev, err := readEvent(*eventPath, stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return verdict.ExitError
	}
	if *manifestPath == "" {
		*manifestPath = os.Getenv(manifest.EnvPath)
	}
	var man *manifest.Manifest
	var manErr error
	if *manifestPath != "" {
		man, manErr = manifest.Load(*manifestPath)
	}
	now := time.Now()
	result := evaluation.Run(ev, man, manErr, evaluation.Options{Enforce: *enforce, Now: now})
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return verdict.ExitError
	}
	if man != nil {
		if err := register.Append(man.Register.Path, ev, result, now); err != nil {
			fmt.Fprintf(stderr, "zapis rejestru naruszeń nie powiódł się: %v\n", err)
		}
	}
	if (manErr != nil || man == nil) && *enforce {
		return verdict.ExitError
	}
	return verdict.ExitCode(result.Decision)
}

func readEvent(path string, stdin io.Reader) (*event.Event, error) {
	if path == "-" {
		return event.Read(stdin)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return event.Read(file)
}

type moduleRow struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Standard      string `json:"standard"`
	Severity      string `json:"severity"`
	DefaultMode   string `json:"default_mode"`
	NeedsManifest bool   `json:"needs_manifest"`
}

func listModules(args []string, stdout, stderr io.Writer) int {
	asJSON := len(args) == 1 && args[0] == "--json"
	if len(args) > 0 && !asJSON {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	var rows []moduleRow
	for _, m := range registry.All() {
		meta := m.Meta()
		rows = append(rows, moduleRow{meta.ID, meta.Title, meta.Standard, string(meta.Severity), string(meta.DefaultMode), meta.NeedsManifest})
	}
	if asJSON {
		if err := json.NewEncoder(stdout).Encode(rows); err != nil {
			return verdict.ExitError
		}
		return 0
	}
	for _, r := range rows {
		fmt.Fprintf(stdout, "%-48s %-8s %-8s %s\n", r.ID, r.Severity, r.DefaultMode, r.Title)
	}
	fmt.Fprintf(stdout, "modułów: %d\n", len(rows))
	return 0
}

func manifestCommand(args []string, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 1 && args[0] == "schema":
		_, _ = stdout.Write(manifest.SchemaJSON)
		return 0
	case len(args) == 2 && args[0] == "validate":
		m, err := manifest.Load(args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return verdict.ExitError
		}
		fmt.Fprintf(stdout, "manifest poprawny: serwer %s, nadpisań reguł: %d, wyjątków: %d\n", m.Server.Name, len(m.Rules), len(m.Exceptions))
		return 0
	}
	fmt.Fprint(stderr, usage)
	return verdict.ExitError
}
