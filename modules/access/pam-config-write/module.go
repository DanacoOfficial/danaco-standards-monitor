// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package pamconfigwrite implements access.pam-config-write.
package pamconfigwrite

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
		ID:          "access.pam-config-write",
		Title:       "Zapis plików w /etc/pam.d/ jest zarezerwowany dla kont administracyjnych.",
		Standard:    "Zasada uprawnień Danaco: zmiany PAM wprowadza wyłącznie wdrożenie konfiguracji; agent nie modyfikuje PAM.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !strings.HasPrefix(ctx.Event.Object.Path, "/etc/pam.d/") {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana konfiguracji PAM w " + ctx.Event.Object.Path + " przez konto o roli " + string(role) + ".",
		Fix:     "Zmiana PAM wprowadzana jest wyłącznie przez wdrożenie konfiguracji uruchamiane przez Danaco Official.",
	}}
}

func init() { registry.Register(rule{}) }
