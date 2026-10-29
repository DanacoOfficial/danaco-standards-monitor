// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package trashwrite implements lifecycle.trash-write.
package trashwrite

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
		ID:            "lifecycle.trash-write",
		Title:         "Zapis w katalogu kosza jest zarezerwowany dla narzędzia kosza (konta usługi kosza).",
		Standard:      "Zasada kosza Danaco: katalog kosza (`paths.trash` z manifestu) zasila wyłącznie narzędzie kosza (rm z nakładką kosza, usługa opróżniania kosza).",
		Severity:      verdict.Error,
		DefaultMode:   verdict.Block,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	trash := strings.TrimSuffix(ctx.Manifest.Paths.Trash, "/")
	path := ctx.Event.Object.Path
	if trash == "" || path == "" || !strings.HasPrefix(path, trash+"/") {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zapis w katalogu kosza " + path + " przez konto " + string(role) + " jest zarezerwowany dla narzędzia kosza.",
		Fix:     "Nie zapisuj plików w katalogu kosza; usuwanie plików prowadzi narzędzie rm (nakładka kosza) albo usługa opróżniania kosza.",
	}}
}

func init() { registry.Register(rule{}) }
