// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package evaluation_test

import (
	"errors"
	"testing"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/evaluation"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/moduletest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/all"
)

func fileEvent(path, content string) *event.Event {
	return &event.Event{
		Schema: event.Schema, Action: event.FileWrite,
		Actor:  event.Actor{Role: event.RoleAgent},
		Object: event.Object{Kind: event.KindFile, Path: path, Content: &content},
	}
}

func findingFor(v verdict.Verdict, rule string) *verdict.Finding {
	for i := range v.Findings {
		if v.Findings[i].Rule == rule {
			return &v.Findings[i]
		}
	}
	return nil
}

func TestGenericModeSkipsEnvironmentModules(t *testing.T) {
	ev := &event.Event{
		Schema: event.Schema, Action: event.FileWrite,
		Actor:  event.Actor{Role: event.RoleAgent},
		Object: event.Object{Kind: event.KindFile, Path: "/etc/environment", Content: ptr("x")},
	}
	v := evaluation.Run(ev, nil, nil, evaluation.Options{})
	if v.Decision != verdict.BlockDown || findingFor(v, "access.environment-write") == nil {
		t.Fatalf("oczekiwano blokady za zapis /etc/environment: %+v", v)
	}
	v = evaluation.Run(fileEvent("/tmp/aggregate.py", "print(1)\n"), nil, nil, evaluation.Options{})
	skipped := false
	for _, s := range v.Skipped {
		skipped = skipped || s.Rule == "variables.hardcoded-account"
	}
	if v.Manifest.Loaded || len(v.Skipped) == 0 || !skipped {
		t.Errorf("tryb ogólny powinien pominąć moduły wymagające manifestu: %+v", v.Skipped)
	}
}

func ptr(s string) *string { return &s }

func TestEnforceWithoutManifestBlocks(t *testing.T) {
	v := evaluation.Run(fileEvent("/srv/a/notes.md", "tekst\n"), nil, errors.New("brak pliku"), evaluation.Options{Enforce: true})
	if v.Decision != verdict.BlockDown || findingFor(v, evaluation.ManifestRule) == nil {
		t.Fatalf("brak manifestu w punkcie egzekucji musi blokować: %+v", v)
	}
}

func TestManifestOverridesAndSelection(t *testing.T) {
	m := moduletest.TestManifest(t)
	m.Rules = map[string]verdict.Effect{
		"code-text.*": verdict.Observe, "access.*": verdict.Observe,
		"docs.*": verdict.Observe, "naming.*": verdict.Observe, "variables.*": verdict.Observe,
	}
	content := "package demo\n"
	v := evaluation.Run(fileEvent("/tmp/aggregate.go", content), m, nil, evaluation.Options{})
	f := findingFor(v, "docs.license-header")
	if f == nil || f.Effect != verdict.Observe || v.Decision != verdict.Allow {
		t.Fatalf("tryb obserwacji z manifestu nie może blokować: %+v", v)
	}
	m.Rules = map[string]verdict.Effect{"docs.license-header": verdict.Off, "code-text.*": verdict.Observe, "access.*": verdict.Observe}
	v = evaluation.Run(fileEvent("/tmp/aggregate.go", content), m, nil, evaluation.Options{})
	if findingFor(v, "docs.license-header") != nil {
		t.Fatalf("reguła wyłączona w manifeście nie może dawać ustaleń: %+v", v)
	}
}

func TestExceptionSuppressesFinding(t *testing.T) {
	m := moduletest.TestManifest(t)
	m.Exceptions = []manifest.Exception{{Rule: "docs.license-header", PathGlob: "/srv/example/legacy/**", Reason: "dawne pliki", Until: "2026-12-31"}}
	now := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	v := evaluation.Run(fileEvent("/srv/example/legacy/old.go", "package legacy\n"), m, nil, evaluation.Options{Now: now})
	if findingFor(v, "docs.license-header") != nil {
		t.Fatalf("wyjątek nie zadziałał: %+v", v)
	}
}

func TestSelectionByAction(t *testing.T) {
	command := "git commit -m \"zły komunikat bez konwencji\""
	ev := &event.Event{Schema: event.Schema, Action: event.GitCommit, Object: event.Object{Kind: event.KindCommand, Command: command}}
	v := evaluation.Run(ev, nil, nil, evaluation.Options{})
	if findingFor(v, "vcs.commit-message-form") == nil || findingFor(v, "code-text.file-length") != nil {
		t.Fatalf("niewłaściwy dobór modułów dla git.commit: %+v", v)
	}
}

func TestReferenceDirectoryIsOutsideFileRules(t *testing.T) {
	m := moduletest.TestManifest(t)
	content := "package demo\n"
	inside := evaluation.Run(fileEvent(m.Paths.Projects+"/demo/repository/x.go", content), m, nil, evaluation.Options{})
	if findingFor(inside, "docs.license-header") == nil {
		t.Fatalf("plik w repository/ bez nagłówka musi dawać ustalenie: %+v", inside)
	}
	outside := evaluation.Run(fileEvent(m.Paths.Projects+"/demo/reference/x.go", content), m, nil, evaluation.Options{})
	if findingFor(outside, "docs.license-header") != nil {
		t.Fatalf("katalog reference/ jest poza regułami nagłówków i nazw: %+v", outside)
	}
}
