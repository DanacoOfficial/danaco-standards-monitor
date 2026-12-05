// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package releaselayout implements project.release-layout.
package releaselayout

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "project.release-layout",
		Title:         "Wydania leżą w releases/<element>/<RRRRMMDD-GGMMSS>-<commit>/ i mają katalog .release/.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 7.4; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

var elementName = regexp.MustCompile(`^[a-z0-9]+$`)

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return nil
	}
	var results []module.Result
	root := filepath.Join(project, "releases")
	for _, element := range projectscan.Entries(root) {
		elementPath := filepath.Join(root, element.Name())
		if !element.IsDir() || !elementName.MatchString(element.Name()) {
			results = append(results, module.Result{Path: elementPath, Message: fmt.Sprintf("Wpis %s w releases/ nie jest katalogiem elementu ([a-z0-9]+).", element.Name()),
				Fix: "Usuń wpis; releases/ zawiera tylko katalogi elementów z wydaniami."})
			continue
		}
		for _, release := range projectscan.Entries(elementPath) {
			releasePath := filepath.Join(elementPath, release.Name())
			label := projectscan.Relative(project, releasePath)
			if !release.IsDir() || !projectscan.ReleaseID.MatchString(release.Name()) {
				results = append(results, module.Result{Path: releasePath, Message: fmt.Sprintf("Wpis %s nie ma nazwy wydania RRRRMMDD-GGMMSS-commit.", label),
					Fix: "Wydania tworzy wyłącznie danaco-release build; inne wpisy usuń."})
				continue
			}
			if info, err := os.Stat(filepath.Join(releasePath, ".release")); !os.IsPermission(err) && (err != nil || !info.IsDir()) {
				results = append(results, module.Result{Path: releasePath, Message: fmt.Sprintf("Wydanie %s nie ma katalogu .release/ z metadanymi budowy.", label),
					Fix: "Zbuduj wydanie ponownie programem danaco-release build."})
			}
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
