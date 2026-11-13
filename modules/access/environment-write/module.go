// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package environmentwrite implements access.environment-write.
package environmentwrite

import (
	"path"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var protectedPaths = map[string]bool{
	"/etc/environment": true, "/etc/fstab": true, "/etc/hosts": true, "/etc/hostname": true,
	"/etc/resolv.conf": true, "/etc/nsswitch.conf": true, "/etc/machine-id": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.environment-write",
		Title:       "Zapis plików systemowych środowiska (/etc/environment, /etc/fstab, /etc/hosts, …) jest zarezerwowany dla kont administracyjnych.",
		Standard:    "Zasada uprawnień Danaco: pliki systemowe wprowadzające środowisko konta i system plików modyfikuje wyłącznie wdrożenie konfiguracji.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	raw := ctx.Event.Object.Path
	clean := path.Clean(raw)
	if !protectedPaths[clean] {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana pliku systemowego " + raw + " przez konto o roli " + string(role) + ".",
		Fix:     "Zmiana plików systemowych środowiska wprowadzana jest wyłącznie przez wdrożenie konfiguracji.",
	}}
}

func init() { registry.Register(rule{}) }
