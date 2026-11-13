// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sudoerswrite implements access.sudoers-write.
package sudoerswrite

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
		ID:          "access.sudoers-write",
		Title:       "Zapis plików reguł sudo (/etc/sudoers, /etc/sudoers.d/*) jest zarezerwowany dla kont administracyjnych.",
		Standard:    "Zasada reguł sudo Danaco: reguły sudo wprowadza wyłącznie Danaco Official przez wdrożenie konfiguracji; zmiana przez agenta jest naruszeniem bramy uprawnień.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if path != "/etc/sudoers" && !strings.HasPrefix(path, "/etc/sudoers.d/") {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana reguł sudo w " + path + " przez konto o roli " + string(role) + ".",
		Fix:     "Reguły sudo wprowadza wyłącznie wdrożenie konfiguracji uruchamiane przez Danaco Official.",
	}}
}

func init() { registry.Register(rule{}) }
