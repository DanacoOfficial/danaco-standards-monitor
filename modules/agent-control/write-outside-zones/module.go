// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package writezones implements agent-control.write-outside-zones.
package writezones

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "agent-control.write-outside-zones",
		Title:         "Agent zapisuje pliki wyłącznie w strefach zapisu z manifestu: katalogach projektów, katalogu notatek sesji i strefie tymczasowej.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 8; decyzja Danaco Official z 2026-12-05 (miejsca zapisu agentów)",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Actor.Role != event.RoleAgent && ctx.Event.Actor.Role != event.RoleSubagent {
		return nil
	}
	path := filepath.Clean(ctx.Event.Object.Path)
	zones := append([]string{}, ctx.Manifest.WriteZones.ProjectRoots...)
	zones = append(zones, ctx.Manifest.WriteZones.Temporary...)
	for _, zone := range zones {
		if within(path, zone) {
			return nil
		}
	}
	if within(path, ctx.Manifest.WriteZones.SessionWork) {
		return nil
	}
	return []module.Result{{Message: fmt.Sprintf("Plik %s leży poza strefami zapisu agentów.", path),
		Fix: "Zapisuj wyniki w katalogu projektu (repository/ albo worktrees/), notatki w katalogu work/ sesji, pliki tymczasowe w katalogu tmp konta."}}
}

// within reports whether the path lies in the zone; the zone may contain * segments.
func within(path, zone string) bool {
	zoneParts := strings.Split(strings.Trim(filepath.Clean(zone), "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	if len(pathParts) < len(zoneParts) {
		return false
	}
	for index, part := range zoneParts {
		if matched, _ := filepath.Match(part, pathParts[index]); !matched {
			return false
		}
	}
	return true
}

func init() { registry.Register(rule{}) }
