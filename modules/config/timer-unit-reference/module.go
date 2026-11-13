// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package timerunitreference implements config.timer-unit-reference.
package timerunitreference

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	timerSection    = regexp.MustCompile(`(?m)^\[Timer\]`)
	activatesLine   = regexp.MustCompile(`(?m)^(?:Unit|OnCalendar|OnBootSec|OnStartupSec|OnActiveSec|OnUnitActiveSec|OnUnitInactiveSec|OnClockChange|OnTimezoneChange)\s*=`)
	activatesTarget = regexp.MustCompile(`(?m)^Unit\s*=\s*([^\s]+)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.timer-unit-reference",
		Title:       "Timer wskazuje jednostkę aktywowaną pod kluczem Unit= albo polega na nazwie z pary.",
		Standard:    "systemd.timer(5): timer aktywuje jednostkę o tej samej nazwie podstawowej lub jednostkę wskazaną w kluczu `Unit=`.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Ext != "timer" {
		return nil
	}
	text, _ := ctx.Content()
	if !timerSection.MatchString(text) {
		return nil
	}
	if match := activatesTarget.FindStringSubmatch(text); match != nil {
		if match[1] != "" {
			return nil
		}
	}
	if !activatesLine.MatchString(text) {
		return []module.Result{{
			Message: "Timer " + ctx.Info.Base + " nie ma w sekcji [Timer] ani OnCalendar=, ani OnBoot/OnActive, ani Unit=.",
			Fix:     "Dodaj klucz wyzwolenia (np. OnCalendar=daily, OnBootSec=5min) albo wskaż wprost Unit=<nazwa>.service.",
		}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
