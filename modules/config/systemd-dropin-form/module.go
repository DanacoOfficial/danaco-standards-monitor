// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package systemddropinform implements config.systemd-dropin-form.
package systemddropinform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var dropinDir = regexp.MustCompile(`/[^/]+\.(service|timer|socket|path|mount|target|slice|scope|automount|swap|device)\.d/[^/]+$`)
var sectionHeader = regexp.MustCompile(`(?m)^\[[A-Za-z-]+\]`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.systemd-dropin-form",
		Title:       "Plik drop-in systemd ma rozszerzenie .conf i zawiera co najmniej jedną sekcję w nawiasach kwadratowych.",
		Standard:    "systemd.unit(5): pliki drop-in w katalogu `<jednostka>.<rozszerzenie>.d/` mają rozszerzenie `.conf`; muszą zawierać co najmniej jedną sekcję (np. [Service]).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON, classify.Systemd, classify.Other, classify.TOML},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if !dropinDir.MatchString(path) {
		return nil
	}
	if !strings.HasSuffix(path, ".conf") {
		return []module.Result{{
			Message: "Plik drop-in " + path + " nie ma rozszerzenia .conf.",
			Fix:     "Nadaj plikowi drop-in rozszerzenie .conf; systemd pomija pliki w katalogu drop-in o innym rozszerzeniu.",
		}}
	}
	text, _ := ctx.Content()
	if sectionHeader.MatchString(text) {
		return nil
	}
	return []module.Result{{
		Message: "Plik drop-in " + path + " nie zawiera żadnej sekcji w nawiasach kwadratowych.",
		Fix:     "Dopisz nagłówek sekcji (np. [Service], [Unit], [Timer]).",
	}}
}

func init() { registry.Register(rule{}) }
