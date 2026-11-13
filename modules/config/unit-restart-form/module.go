// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitrestartform implements config.unit-restart-form.
package unitrestartform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	serviceSection = regexp.MustCompile(`(?m)^\[Service\]`)
	typeLine       = regexp.MustCompile(`(?m)^Type\s*=\s*([^\s]+)`)
	restartLine    = regexp.MustCompile(`(?m)^Restart\s*=\s*([^\s]+)`)
)

var allowedRestart = map[string]bool{
	"always": true, "on-failure": true, "on-abnormal": true, "on-watchdog": true, "on-abort": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-restart-form",
		Title:       "Jednostka usługi stale działającej ma Restart=on-failure albo always.",
		Standard:    "Standard jednostek Danaco: usługa produkcyjna wraca po awarii automatycznie; Restart=no jest dopuszczony wyłącznie dla usług Type=oneshot.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Ext != "service" {
		return nil
	}
	text, _ := ctx.Content()
	if !serviceSection.MatchString(text) {
		return nil
	}
	if match := typeLine.FindStringSubmatch(text); match != nil && strings.EqualFold(match[1], "oneshot") {
		return nil
	}
	match := restartLine.FindStringSubmatch(text)
	if match != nil && allowedRestart[strings.ToLower(match[1])] {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka usługi stale działającej " + ctx.Info.Base + " nie ustawia Restart na jedną z wartości on-failure, always, on-abnormal, on-watchdog, on-abort.",
		Fix:     "Dodaj do sekcji [Service] linię: Restart=on-failure (albo always, zależnie od wymagania).",
	}}
}

func init() { registry.Register(rule{}) }
