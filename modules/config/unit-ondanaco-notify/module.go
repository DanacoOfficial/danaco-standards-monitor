// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitondanaconotify implements config.unit-ondanaco-notify.
package unitondanaconotify

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var onFailure = regexp.MustCompile(`(?m)^OnFailure\s*=\s*([^\n]*)$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-ondanaco-notify",
		Title:       "Jednostka danaco-*.service kieruje awarię do danaco-notify.",
		Standard:    "Standard jednostek Danaco: każda jednostka danaco-*.service ma OnFailure=danaco-notify@%n.service, aby awaria trafiła do dziennika danaco-notify i do powiadomienia.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Ext != "service" || !strings.HasPrefix(ctx.Info.Base, "danaco-") {
		return nil
	}
	text, _ := ctx.Content()
	for _, match := range onFailure.FindAllStringSubmatch(text, -1) {
		if strings.Contains(match[1], "danaco-notify") {
			return nil
		}
	}
	return []module.Result{{
		Message: "Jednostka " + ctx.Info.Base + " nie kieruje awarii do danaco-notify.",
		Fix:     "Dopisz w sekcji [Unit] linię: OnFailure=danaco-notify@%n.service (drop-in w danaco-config zakłada ten wiersz dla wszystkich danaco-*.service — tutaj dodaj go wprost).",
	}}
}

func init() { registry.Register(rule{}) }
