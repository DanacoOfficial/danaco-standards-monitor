// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package workbranches implements project.work-branches.
package workbranches

import (
	"fmt"
	"path/filepath"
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
		ID:            "project.work-branches",
		Title:         "Repozytorium ma najwyżej jedną gałąź roboczą lokalnie i najwyżej jedną zdalną (poza main).",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.2; decyzja Danaco Official z 2026-12-05",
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
		for _, side := range []struct{ label, ref, prefix string }{
			{"lokalnych", "refs/heads", ""}, {"zdalnych (origin)", "refs/remotes/origin", "origin/"},
		} {
			output, err := ctx.Probe.Git(repository, "for-each-ref", "--format=%(refname:short)", side.ref)
			if err != nil {
				results = append(results, module.Result{Path: repository, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać gałęzi %s (%v).", name, side.label, err),
					Fix: "Sprawdź, czy katalog jest klonem git."})
				continue
			}
			var work []string
			for _, branch := range strings.Fields(output) {
				branch = strings.TrimPrefix(branch, side.prefix)
				if branch != "main" && branch != "HEAD" && branch != "origin" {
					work = append(work, branch)
				}
			}
			if len(work) > 1 {
				results = append(results, module.Result{Path: filepath.Join(repository, ".git"),
					Message: fmt.Sprintf("Repozytorium %s ma %d gałęzi roboczych %s (%s); dozwolona jest najwyżej jedna.", name, len(work), side.label, strings.Join(work, ", ")),
					Fix:     "Scal albo usuń zbędne gałęzie; trunk-based development dopuszcza krótką gałąź zmiany obok main."})
			}
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
