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

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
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
	ctx := module.NewContext(ev, classify.Of(ev), man)
	return m.Check(ctx)
}
