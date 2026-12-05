// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package rootentries implements project.root-entries.
package rootentries

import (
	"fmt"
	"path/filepath"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "project.root-entries",
		Title:         "Katalog projektu ma w korzeniu wyłącznie wpisy ze standardu (bez materials, docs, artifacts, build, nexus-results i plików luźnych).",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 2.2; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

// allowed lists the root entries of a project directory (standard 2.2).
var allowed = map[string]bool{
	"README.md": true, "repository": true, "repositories": true, "worktrees": true, "releases": true, "environments": true,
	"data": true, "logs": true, "requests": true, "danaco-official": true, "reference": true, ".deployments.lock": true,
}

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return nil
	}
	var results []module.Result
	for _, entry := range projectscan.Entries(project) {
		if allowed[entry.Name()] {
			continue
		}
		kind := "plik"
		if entry.IsDir() {
			kind = "katalog"
		}
		results = append(results, module.Result{
			Path:    filepath.Join(project, entry.Name()),
			Message: fmt.Sprintf("Wpis %s (%s) w korzeniu projektu %s nie należy do układu standardu.", entry.Name(), kind, filepath.Base(project)),
			Fix:     "Przenieś dokumenty do repository/docs/, usuń wyniki pracy i pliki tymczasowe; w korzeniu projektu nie ma katalogów build, materials, docs, artifacts ani nexus-results.",
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
