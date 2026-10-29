// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package programswrite implements access.programs-write.
package programswrite

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "access.programs-write",
		Title:         "Zapis do katalogu programów nexusa jest zarezerwowany dla kont administracyjnych.",
		Standard:      "Katalog programów nexusa (paths.programs manifestu) jest tylko do odczytu dla kont agentów; wpisy do rejestru programów prowadzi narzędzie wdrożenia programu.",
		Severity:      verdict.Error,
		DefaultMode:   verdict.Block,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	programs := ctx.Manifest.Paths.Programs
	if programs == "" {
		return nil
	}
	path := ctx.Event.Object.Path
	if path == "" || !strings.HasPrefix(path, strings.TrimSuffix(programs, "/")+"/") {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zapis do katalogu programów nexusa " + path + " jest zarezerwowany dla kont administracyjnych.",
		Fix:     "Nie zapisuj plików w katalogu programów. Dodanie nowego programu albo zmianę istniejącego wprowadza wdrożenie programu uruchamiane przez konto administracyjne.",
	}}
}

func init() { registry.Register(rule{}) }
