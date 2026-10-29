// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package environmentsstructure implements project.environments-structure.
package environmentsstructure

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var environmentPath = regexp.MustCompile(`/environments/([^/]+)(/|$)`)

var allowedStages = map[string]bool{
	"staging": true, "production": true, "rollback": true, "previews": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "project.environments-structure",
		Title:       "Pierwszy segment po /environments/ to etap z listy: staging, production, rollback, previews.",
		Standard:    "Standard projektów Danaco: `environments/<etap>/` grupuje stan wydania; etapy mają stałe nazwy.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if path == "" {
		return nil
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range environmentPath.FindAllStringSubmatch(path, -1) {
		stage := match[1]
		if allowedStages[stage] || seen[stage] {
			continue
		}
		seen[stage] = true
		results = append(results, module.Result{
			Message: "Katalog etapu środowiska " + stage + " nie należy do listy staging, production, rollback, previews.",
			Fix:     "Użyj nazwy staging (próba), production (produkcja), rollback (rejestr cofnięć) albo previews (podgląd).",
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
