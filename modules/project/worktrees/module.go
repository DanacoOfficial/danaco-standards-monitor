// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package worktrees implements project.worktrees.
package worktrees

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
		ID:            "project.worktrees",
		Title:         "Każdy katalog w worktrees/ jest zarejestrowanym drzewem roboczym istniejącej gałęzi, a każde zarejestrowane drzewo ma katalog.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 2.2; decyzja Danaco Official z 2026-12-05",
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
	repositories := projectscan.Repositories(project)
	if len(repositories) != 1 {
		return nil
	}
	repository := repositories[0]
	listing, err := ctx.Probe.Git(repository, "worktree", "list", "--porcelain")
	if err != nil {
		return []module.Result{{Path: repository, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać drzew roboczych (%v).", filepath.Base(project), err),
			Fix: "Sprawdź, czy repository/ jest klonem git."}}
	}
	registered := map[string]bool{}
	for _, line := range strings.Split(listing, "\n") {
		if path, found := strings.CutPrefix(line, "worktree "); found {
			registered[resolve(path)] = true
		}
	}
	var results []module.Result
	root := filepath.Join(project, "worktrees")
	for _, group := range projectscan.Entries(root) {
		groupPath := filepath.Join(root, group.Name())
		if !group.IsDir() {
			results = append(results, loose(project, groupPath))
			continue
		}
		if registered[resolve(groupPath)] {
			continue
		}
		children := 0
		for _, child := range projectscan.Entries(groupPath) {
			children++
			childPath := filepath.Join(groupPath, child.Name())
			if !child.IsDir() || !registered[resolve(childPath)] {
				results = append(results, loose(project, childPath))
			}
		}
		if children == 0 {
			results = append(results, module.Result{Path: groupPath, Message: fmt.Sprintf("Katalog %s jest pusty i nie jest drzewem roboczym.", projectscan.Relative(project, groupPath)),
				Fix: "Usuń pusty katalog; worktrees/ zawiera tylko drzewa robocze istniejących gałęzi."})
		}
	}
	resolvedRoot := resolve(root)
	for path := range registered {
		if path != resolve(repository) && strings.HasPrefix(path, resolvedRoot+"/") {
			if _, err := projectscan.Stat(path); err != nil {
				results = append(results, module.Result{Path: path, Message: fmt.Sprintf("Drzewo robocze %s jest zarejestrowane, a jego katalog nie istnieje.", projectscan.Relative(project, path)),
					Fix: "Wykonaj git worktree prune w repository/."})
			}
		}
	}
	return results
}

func loose(project, path string) module.Result {
	return module.Result{Path: path, Message: fmt.Sprintf("Wpis %s w worktrees/ nie jest zarejestrowanym drzewem roboczym gałęzi.", projectscan.Relative(project, path)),
		Fix: "Usuń wpis albo utwórz drzewo poleceniem git worktree add worktrees/<typ>/<nazwa> <gałąź>; pliki robocze nie leżą w worktrees/."}
}

func resolve(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}

func init() { registry.Register(rule{}) }
