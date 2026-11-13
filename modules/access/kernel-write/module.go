// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package kernelwrite implements access.kernel-write.
package kernelwrite

import (
	"path"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// kernelPath pokrywa pliki parametrów jądra: /proc/sys, /sys/kernel, /sys/fs/*,
// a także deklaracje sysctl: /etc/sysctl.conf, /etc/sysctl.d.
var kernelPath = regexp.MustCompile(`^(?:/proc/sys(?:/|$)|/sys/kernel(?:/|$)|/sys/fs(?:/|$)|/etc/sysctl\.conf(?:/|$)|/etc/sysctl\.d(?:/|$)|/usr/lib/sysctl\.d(?:/|$)|/run/sysctl\.d(?:/|$))`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.kernel-write",
		Title:       "Zapis parametrów jądra (sysctl, /proc/sys, /sys/kernel) jest zarezerwowany dla konta administracyjnego i usługi.",
		Standard:    "Zasada uprawnień Danaco: parametry jądra wprowadza wyłącznie wdrożenie konfiguracji; agent nie modyfikuje jądra samodzielnie.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	raw := ctx.Event.Object.Path
	clean := path.Clean(raw)
	if !kernelPath.MatchString(clean) {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana parametru jądra w " + raw + " przez konto o roli " + string(role) + ".",
		Fix:     "Zmiana wprowadzana jest przez wdrożenie konfiguracji (rola `service`) albo konto administracyjne (rola `official`).",
	}}
}

func init() { registry.Register(rule{}) }
