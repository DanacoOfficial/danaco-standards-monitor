// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package writerepository implements project.write-outside-repository.
package writerepository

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
		ID:            "project.write-outside-repository",
		Title:         "Agent zapisuje w katalogu projektu wyłącznie w repository/, worktrees/ i danaco-official/.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 4; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

var allowedAreas = map[string]bool{"repository": true, "repositories": true, "worktrees": true, "danaco-official": true, "reference": true}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Actor.Role != event.RoleAgent && ctx.Event.Actor.Role != event.RoleSubagent {
		return nil
	}
	path := filepath.Clean(ctx.Event.Object.Path)
	for _, root := range ctx.Manifest.WriteZones.ProjectRoots {
		rel, err := filepath.Rel(filepath.Clean(root), path)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		parts := strings.Split(rel, string(filepath.Separator))
		area := 1
		if len(parts) >= 2 && projectscan.IsGroup(filepath.Join(root, parts[0])) {
			if parts[1] == "README.md" || parts[1] == projectscan.AccountDirectory {
				return nil
			}
			area = 2
		}
		if len(parts) <= area || allowedAreas[parts[area]] {
			return nil
		}
		return []module.Result{{Message: fmt.Sprintf("Plik %s leży w katalogu projektu %s poza repository/ i worktrees/.", path, strings.Join(parts[:area], "/")),
			Fix: "Kod i dokumenty zapisuj w repository/ (na gałęzi w worktrees/); wyniki pracy i pliki tymczasowe nie należą do katalogu projektu."}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
