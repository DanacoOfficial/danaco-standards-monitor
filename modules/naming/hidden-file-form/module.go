// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hiddenfileform implements naming.hidden-file-form.
package hiddenfileform

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var knownHidden = map[string]bool{
	".gitignore": true, ".gitattributes": true, ".gitleaksignore": true, ".editorconfig": true,
	".dockerignore": true, ".env.example": true, ".nvmrc": true, ".node-version": true,
	".python-version": true, ".rubocop.yml": true, ".eslintrc.json": true, ".prettierrc": true,
	".prettierrc.json": true, ".ruff.toml": true, ".flake8": true, ".mailmap": true,
	".git-blame-ignore-revs": true, ".tool-versions": true, ".version": true,
}

var knownHiddenDirectories = map[string]bool{
	".git": true, ".github": true, ".gitlab": true, ".vscode": true, ".idea": true, ".config": true,
	".cache": true, ".local": true, ".ssh": true, ".claude": true, ".dvc": true, ".husky": true, ".circleci": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.hidden-file-form",
		Title:       "Plik z nazwą zaczynającą się od kropki pochodzi z typowej listy konfiguracji narzędzi.",
		Standard:    "Standard nazw Danaco: ukryte pliki (prefiks `.`) są zarezerwowane dla konfiguracji narzędzi; własne pliki ukryte zaśmiecają katalog.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := ctx.Info.Base
	if !strings.HasPrefix(name, ".") {
		return nil
	}
	if knownHidden[name] {
		return nil
	}
	for directory := range knownHiddenDirectories {
		if strings.Contains(ctx.Event.Object.Path, "/"+directory+"/") {
			return nil
		}
	}
	return []module.Result{{
		Message: "Nazwa pliku " + name + " zaczyna się od kropki poza znaną listą plików konfiguracji narzędzi.",
		Fix:     "Jeżeli plik jest konfiguracją narzędzia, umieść go w podkatalogu narzędzia (.github/, .vscode/, …); w przeciwnym razie nadaj nazwę bez prefiksu `.`.",
	}}
}

func init() { registry.Register(rule{}) }
