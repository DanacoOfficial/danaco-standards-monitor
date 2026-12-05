// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/evaluation"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/probe"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/register"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// scanActions maps the scan kind to the action of the event: project and temporary scans read only the local file system and git,
// the remote scan reads GitHub through gh.
var scanActions = map[string]event.Action{
	"project":   event.ScanPath,
	"temporary": event.ScanPath,
	"remote":    event.ScanRemote,
}

// scan builds a scan event for a directory and evaluates it with the real data source (git, gh, /proc).
func scan(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	manifestPath := flags.String("manifest", "", "ścieżka manifestu serwera (wymagana)")
	format := flags.String("format", "json", "postać wyniku: json albo text")
	if len(args) < 2 {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	kind, target := args[0], args[1]
	if err := flags.Parse(args[2:]); err != nil || (*format != "json" && *format != "text") {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	action, known := scanActions[kind]
	if !known || !filepath.IsAbs(target) {
		fmt.Fprint(stderr, usage)
		return verdict.ExitError
	}
	if *manifestPath == "" {
		*manifestPath = os.Getenv(manifest.EnvPath)
	}
	man, err := manifest.Load(*manifestPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return verdict.ExitError
	}
	ev := &event.Event{Schema: event.Schema, Action: action, Actor: event.Actor{Account: os.Getenv("USER"), Role: event.RoleService, Session: "scan"},
		Object: event.Object{Kind: event.KindPath, Path: filepath.Clean(target)}}
	if err := ev.Validate(); err != nil {
		fmt.Fprintln(stderr, err)
		return verdict.ExitError
	}
	now := time.Now()
	result := evaluation.Run(ev, man, nil, evaluation.Options{Now: now, Probe: probe.System{}})
	if *format == "text" {
		printFindings(stdout, result)
	} else if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return verdict.ExitError
	}
	if err := register.Append(man.Register.Path, ev, result, now); err != nil {
		fmt.Fprintf(stderr, "zapis rejestru naruszeń nie powiódł się: %v\n", err)
	}
	return verdict.ExitCode(result.Decision)
}

func printFindings(stdout io.Writer, result verdict.Verdict) {
	for _, finding := range result.Findings {
		fmt.Fprintf(stdout, "[%s] [%s] %s Poprawka: %s\n", finding.Rule, finding.Effect, finding.Message, finding.Fix)
	}
	fmt.Fprintf(stdout, "ustaleń: %d, modułów: %d, pominiętych: %d, decyzja: %s\n", len(result.Findings), result.ModulesRun, len(result.Skipped), result.Decision)
}
