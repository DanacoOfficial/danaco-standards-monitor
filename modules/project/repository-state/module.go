// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package repositorystate implements project.repository-state.
package repositorystate

import (
	"fmt"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "project.repository-state",
		Title:         "Repozytorium w repository/ jest na gałęzi main i ma czyste drzewo robocze.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 11; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
		NeedsProbe:    true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return nil
	}
	var results []module.Result
	for _, repository := range projectscan.Repositories(project) {
		name := projectscan.Relative(project, repository)
		branch, err := ctx.Probe.Git(repository, "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			results = append(results, module.Result{Path: repository, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać gałęzi (%v).", name, err),
				Fix: "Sprawdź, czy katalog jest klonem git."})
			continue
		}
		if branch = strings.TrimSpace(branch); branch != "main" {
			results = append(results, module.Result{Path: repository, Message: fmt.Sprintf("Repozytorium %s jest na gałęzi %s zamiast main.", name, branch),
				Fix: "Przełącz klon na main; praca na gałęziach odbywa się w worktrees/<typ>/<nazwa>."})
		}
		status, err := ctx.Probe.Git(repository, "status", "--porcelain=v1", "--untracked-files=normal")
		if err != nil {
			results = append(results, module.Result{Path: repository, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać stanu drzewa (%v).", name, err),
				Fix: "Sprawdź, czy katalog jest klonem git."})
			continue
		}
		if lines := nonEmpty(status); len(lines) > 0 {
			sample := lines
			if len(sample) > 3 {
				sample = sample[:3]
			}
			results = append(results, module.Result{Path: repository,
				Message: fmt.Sprintf("Repozytorium %s ma niezatwierdzone zmiany albo pliki nieśledzone (%d): %s.", name, len(lines), strings.Join(sample, "; ")),
				Fix:     "Zatwierdź zmiany na gałęzi roboczej w worktrees/ albo usuń pliki; repository/ jest czystym klonem main."})
		}
	}
	return results
}

func nonEmpty(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

func init() { registry.Register(rule{}) }
