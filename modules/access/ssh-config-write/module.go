// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sshconfigwrite implements access.ssh-config-write.
package sshconfigwrite

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var sshPaths = []string{"/etc/ssh/", "/etc/ssh_config.d/"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.ssh-config-write",
		Title:       "Zapis plików konfiguracji SSH jest zarezerwowany dla kont administracyjnych.",
		Standard:    "Zasada konfiguracji SSH Danaco: pliki w /etc/ssh/ i /etc/ssh_config.d/ wprowadza wyłącznie wdrożenie konfiguracji (danaco-ssh-keys-deploy, danaco-config-deploy).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if path == "" {
		return nil
	}
	hit := false
	for _, prefix := range sshPaths {
		if strings.HasPrefix(path, prefix) {
			hit = true
			break
		}
	}
	if !hit && path != "/etc/sshd_config" {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana konfiguracji SSH w " + path + " przez konto o roli " + string(role) + ".",
		Fix:     "Zmiana plików konfiguracji SSH wprowadzana jest wyłącznie przez wdrożenie konfiguracji (danaco-ssh-keys-deploy, danaco-config-deploy).",
	}}
}

func init() { registry.Register(rule{}) }
