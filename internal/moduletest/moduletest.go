// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package moduletest runs the pass and fail examples of a module.
package moduletest

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/probe"
)

//go:embed manifest.json
var manifestJSON []byte

// Example describes one example file <name>.event.json; content comes from <name>.content.
type Example struct {
	Action          event.Action `json:"action"`
	Kind            event.Kind   `json:"kind"`
	Path            string       `json:"path"`
	Command         string       `json:"command"`
	Manifest        bool         `json:"manifest"`
	PreviousContent *string      `json:"previous_content"`
	ActorRole       event.Role   `json:"actor_role"`
	ActorAccount    string       `json:"actor_account"`
	// Tree describes a directory built in a temporary directory: files, empty directories, symbolic links and file ages in hours.
	// When used, the event path is <temporary directory>/<Root> and the manifest zones point to the temporary directory.
	Files    map[string]string `json:"files"`
	Dirs     []string          `json:"dirs"`
	Links    map[string]string `json:"links"`
	AgeHours map[string]int    `json:"age_hours"`
	Root     string            `json:"root"`
	// Probe supplies answers of git, GitHub and process queries.
	Probe *probe.Fake `json:"probe"`
}

func (e Example) hasTree() bool {
	return len(e.Files) > 0 || len(e.Dirs) > 0 || len(e.Links) > 0
}

// buildTree creates the example tree and returns the temporary directory.
func buildTree(t *testing.T, ex Example) string {
	t.Helper()
	base := t.TempDir()
	for _, dir := range ex.Dirs {
		if err := os.MkdirAll(filepath.Join(base, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range ex.Files {
		full := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range ex.Links {
		full := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
	}
	for name, hours := range ex.AgeHours {
		stamp := time.Now().Add(-time.Duration(hours) * time.Hour)
		if err := os.Chtimes(filepath.Join(base, name), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	return base
}

func TestManifest(t *testing.T) *manifest.Manifest {
	t.Helper()
	m, err := manifest.Parse(manifestJSON)
	if err != nil {
		t.Fatalf("manifest testowy: %v", err)
	}
	return m
}

// Run requires at least one example in testdata/pass and testdata/fail and checks their outcomes.
func Run(t *testing.T, m module.Module) {
	t.Helper()
	for _, dir := range []string{"pass", "fail"} {
		files, _ := filepath.Glob(filepath.Join("testdata", dir, "*.event.json"))
		if len(files) == 0 {
			t.Fatalf("%s: brak przykładów w testdata/%s", m.Meta().ID, dir)
		}
		for _, file := range files {
			results := check(t, m, file)
			name := strings.TrimSuffix(filepath.Base(file), ".event.json")
			if dir == "pass" && len(results) > 0 {
				t.Errorf("%s: przykład poprawny %s dał ustalenia: %+v", m.Meta().ID, name, results)
			}
			if dir == "fail" && len(results) == 0 {
				t.Errorf("%s: przykład błędny %s nie dał ustaleń", m.Meta().ID, name)
			}
			for _, r := range results {
				if r.Message == "" || r.Fix == "" {
					t.Errorf("%s: ustalenie bez komunikatu albo poprawki: %+v", m.Meta().ID, r)
				}
			}
		}
	}
}

func check(t *testing.T, m module.Module, file string) []module.Result {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var ex Example
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	if ex.Kind == "" {
		ex.Kind = event.KindFile
	}
	role := event.RoleAgent
	if ex.ActorRole != "" {
		role = ex.ActorRole
	}
	account := "example-agent"
	if ex.ActorAccount != "" {
		account = ex.ActorAccount
	}
	base := ""
	if ex.hasTree() {
		base = buildTree(t, ex)
		ex.Path = filepath.Join(base, ex.Root)
	}
	ev := &event.Event{
		Schema: event.Schema, Action: ex.Action,
		Actor:  event.Actor{Account: account, Role: role, Session: "example"},
		Object: event.Object{Kind: ex.Kind, Path: ex.Path, Command: ex.Command, PreviousContent: ex.PreviousContent},
	}
	if content, err := os.ReadFile(strings.TrimSuffix(file, ".event.json") + ".content"); err == nil {
		text := string(content)
		ev.Object.Content = &text
	} else if ex.Kind == event.KindFile || ex.Kind == event.KindMessage {
		empty := ""
		ev.Object.Content = &empty
	}
	if err := ev.Validate(); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	var man *manifest.Manifest
	if ex.Manifest {
		man = TestManifest(t)
	}
	if man != nil && base != "" {
		man.Paths.Projects = base
		man.WriteZones.Temporary = []string{base}
		man.ProjectStandard.Layer1Reference = filepath.Join(base, "reference")
	}
	ctx := module.NewContext(ev, classify.Of(ev), man)
	if ex.Probe == nil && m.Meta().NeedsProbe {
		ex.Probe = &probe.Fake{}
	}
	if ex.Probe != nil {
		for key, value := range ex.Probe.GitOutputs {
			ex.Probe.GitOutputs[key] = strings.ReplaceAll(value, "{{ROOT}}", ex.Path)
		}
		for index, value := range ex.Probe.Open {
			ex.Probe.Open[index] = strings.ReplaceAll(value, "{{ROOT}}", ex.Path)
		}
		ctx.Probe = ex.Probe
	}
	return m.Check(ctx)
}
