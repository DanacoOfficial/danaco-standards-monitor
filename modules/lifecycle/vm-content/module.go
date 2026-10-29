// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package vmcontent implements lifecycle.vm-content.
package vmcontent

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
		ID:            "lifecycle.vm-content",
		Title:         "Zapis w katalogu maszyn wirtualnych jest zarezerwowany dla usługi maszyn wirtualnych.",
		Standard:      "Zasada maszyn wirtualnych Danaco: pliki w `<serwer>/danaco-vm/` wprowadza wyłącznie usługa maszyn wirtualnych; agent korzysta z poleceń pośredniczących opisanych w manifeście.",
		Severity:      verdict.Error,
		DefaultMode:   verdict.Block,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	root := strings.TrimSuffix(ctx.Manifest.Server.Root, "/")
	if root == "" {
		return nil
	}
	path := ctx.Event.Object.Path
	base := root + "/danaco-vm"
	if path == "" || !(path == base || strings.HasPrefix(path, base+"/")) {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana pliku " + path + " w katalogu maszyn wirtualnych przez konto o roli " + string(role) + ".",
		Fix:     "Katalog maszyn wirtualnych zasila wyłącznie usługa maszyn wirtualnych; agent korzysta z narzędzia maszyn wirtualnych opisanego w manifeście.",
	}}
}

func init() { registry.Register(rule{}) }
