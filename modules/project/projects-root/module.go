// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package projectsroot implements project.projects-root.
package projectsroot

import (
	"fmt"
	"os"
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
		ID:            "project.projects-root",
		Title:         "Katalog projektów zawiera wyłącznie README.md, katalogi projektów z repository/ albo repositories/ i katalogi grup projektów.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 1 i 2.2; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	root := filepath.Clean(ctx.Manifest.Paths.Projects)
	if filepath.Clean(ctx.Event.Object.Path) != root {
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var results []module.Result
	for _, entry := range entries {
		if entry.Name() == "README.md" {
			continue
		}
		path := filepath.Join(root, entry.Name())
		if !entry.IsDir() {
			results = append(results, module.Result{Path: path, Message: fmt.Sprintf("Plik %s w katalogu projektów nie jest projektem.", entry.Name()),
				Fix: "Usuń plik; katalog projektów zawiera tylko README.md i katalogi projektów."})
			continue
		}
		if projectscan.IsGroup(path) {
			results = append(results, checkGroup(path)...)
			continue
		}
		if !hasRepository(path) {
			results = append(results, module.Result{Path: path, Message: fmt.Sprintf("Katalog %s nie jest projektem: brak repository/ albo repositories/.", entry.Name()),
				Fix: "Usuń katalog wyników pracy albo załóż projekt narzędziem GitRepositoryCreate; wyniki prac leżą w katalogu projektu, nie obok niego."})
		}
	}
	return results
}

// checkGroup verifies a group of projects: README.md, the account directory and project directories only.
func checkGroup(group string) []module.Result {
	var results []module.Result
	for _, entry := range projectscan.Entries(group) {
		path := filepath.Join(group, entry.Name())
		if entry.Name() == "README.md" || (entry.IsDir() && (entry.Name() == projectscan.AccountDirectory || hasRepository(path))) {
			continue
		}
		results = append(results, module.Result{Path: path, Message: fmt.Sprintf("Wpis %s w grupie projektów %s nie jest projektem: brak repository/ albo repositories/.", entry.Name(), filepath.Base(group)),
			Fix: "Grupa projektów zawiera README.md, katalog danaco-official i katalogi projektów z repository/; usuń wpis albo załóż projekt narzędziem GitRepositoryCreate."})
	}
	return results
}

func hasRepository(project string) bool {
	for _, name := range []string{"repository", "repositories"} {
		if info, err := os.Stat(filepath.Join(project, name)); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
