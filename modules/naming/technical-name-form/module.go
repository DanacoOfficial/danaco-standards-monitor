// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package technicalnameform implements naming.technical-name-form.
package technicalnameform

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var allowed = regexp.MustCompile(`^\.?[a-z0-9][a-z0-9._-]*$`)

// conventionalNames are upper-case names fixed by tools and community conventions.
var conventionalNames = map[string]bool{
	"README.md": true, "LICENSE": true, "LICENSE.md": true, "CHANGELOG.md": true, "CONTRIBUTING.md": true,
	"Makefile": true, "Dockerfile": true, "Containerfile": true, "SKILL.md": true, "AGENTS.md": true,
	"CLAUDE.md": true, "SECURITY.md": true, "CODEOWNERS": true, "NOTICE": true, "VERSION": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.technical-name-form",
		Title:       "Nazwa pliku ma postać techniczną: małe litery, cyfry, myślniki, kropki i podkreślenia, bez spacji i polskich znaków.",
		Standard:    "Standard nazw Danaco (skill naming-standards; kontroler technical-name-form-check projektu z 22.10.2026).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := ctx.Info.Base
	if conventionalNames[name] || allowed.MatchString(name) {
		return nil
	}
	return []module.Result{{
		Message: "Nazwa pliku " + name + " nie ma postaci technicznej (wielkie litery, spacje albo znaki spoza ASCII).",
		Fix:     "Nadaj nazwę z małych liter, cyfr i myślników opisującą funkcję pliku, np. raport-zgodnosci.md.",
	}}
}

func init() { registry.Register(rule{}) }
