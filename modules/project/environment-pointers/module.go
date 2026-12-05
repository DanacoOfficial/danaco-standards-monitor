// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package environmentpointers implements project.environment-pointers.
package environmentpointers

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
		ID:            "project.environment-pointers",
		Title:         "Katalog environments/ zawiera wyłącznie wskaźniki na istniejące wydania; production ma current i previous, staging ma current.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 7.4; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return nil
	}
	var results []module.Result
	root := filepath.Join(project, "environments")
	for _, stage := range projectscan.Entries(root) {
		stagePath := filepath.Join(root, stage.Name())
		switch stage.Name() {
		case "staging", "production":
			results = append(results, checkStage(project, stagePath, stage.Name())...)
		case "previews":
			for _, preview := range projectscan.Entries(stagePath) {
				for _, element := range projectscan.Entries(filepath.Join(stagePath, preview.Name())) {
					results = append(results, checkPointer(project, filepath.Join(stagePath, preview.Name(), element.Name()), element.Name())...)
				}
			}
		default:
			results = append(results, module.Result{Path: stagePath, Message: fmt.Sprintf("Wpis %s w environments/ nie jest etapem (staging, production, previews).", stage.Name()),
				Fix: "Usuń wpis; dane leżą w data/, a nie w environments/."})
		}
	}
	return results
}

func checkStage(project, stagePath, stage string) []module.Result {
	var results []module.Result
	for _, element := range projectscan.Entries(stagePath) {
		elementPath := filepath.Join(stagePath, element.Name())
		if !element.IsDir() {
			results = append(results, notPointer(project, elementPath))
			continue
		}
		present := map[string]bool{}
		for _, entry := range projectscan.Entries(elementPath) {
			path := filepath.Join(elementPath, entry.Name())
			if entry.Name() != "current" && entry.Name() != "previous" {
				results = append(results, notPointer(project, path))
				continue
			}
			present[entry.Name()] = true
			results = append(results, checkPointer(project, path, element.Name())...)
		}
		required := []string{"current"}
		if stage == "production" {
			required = append(required, "previous")
		}
		for _, name := range required {
			if !present[name] {
				results = append(results, module.Result{Path: elementPath, Message: fmt.Sprintf("Element %s etapu %s nie ma wskaźnika %s.", element.Name(), stage, name),
					Fix: "Wykonaj danaco-release preview albo promote; production wymaga current i previous, aby cofnięcie było możliwe."})
			}
		}
	}
	return results
}

func checkPointer(project, path, element string) []module.Result {
	label := projectscan.Relative(project, path)
	if !projectscan.IsSymlink(path) {
		return []module.Result{notPointer(project, path)}
	}
	target, ok := projectscan.ResolvesTo(path)
	if !ok {
		return []module.Result{{Path: path, Message: fmt.Sprintf("Wskaźnik %s wskazuje nieistniejące wydanie.", label),
			Fix: "Ustaw wskaźnik poleceniem danaco-release (preview, promote, rollback)."}}
	}
	if !strings.HasPrefix(target, resolvedReleases(project, element)+"/") {
		return []module.Result{{Path: path, Message: fmt.Sprintf("Wskaźnik %s wskazuje poza releases/%s/.", label, element),
			Fix: "Wskaźnik wskazuje wyłącznie wydanie tego samego elementu."}}
	}
	return nil
}

func notPointer(project, path string) module.Result {
	return module.Result{Path: path, Message: fmt.Sprintf("Wpis %s w environments/ nie jest wskaźnikiem na wydanie.", projectscan.Relative(project, path)),
		Fix: "environments/ zawiera wyłącznie dowiązania current i previous; dane przenieś do data/<etap>/<element>/."}
}

func resolvedReleases(project, element string) string {
	path := filepath.Join(project, "releases", element)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

func init() { registry.Register(rule{}) }
