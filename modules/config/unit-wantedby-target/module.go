// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitwantedbytarget implements config.unit-wantedby-target.
package unitwantedbytarget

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
	installSection = regexp.MustCompile(`(?m)^\[Install\]`)
	wantedByLine   = regexp.MustCompile(`(?m)^WantedBy\s*=\s*([^\n]+)`)
)

var allowedTargets = map[string]bool{
	"multi-user.target": true, "default.target": true, "timers.target": true, "sockets.target": true,
	"paths.target": true, "network-online.target": true, "graphical.target": true, "sysinit.target": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-wantedby-target",
		Title:       "Jednostka z sekcją [Install] używa WantedBy z typowej listy celów.",
		Standard:    "Standard jednostek Danaco: usługa włączana przez systemctl enable kieruje się do celu `multi-user.target`, timer do `timers.target`, gniazdo do `sockets.target`.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if !installSection.MatchString(text) {
		return nil
	}
	match := wantedByLine.FindStringSubmatch(text)
	if match == nil {
		return []module.Result{{
			Message: "Jednostka z sekcją [Install] nie ustawia WantedBy=.",
			Fix:     "Dopisz WantedBy=multi-user.target (albo timers.target dla timera, sockets.target dla gniazda).",
		}}
	}
	target := strings.TrimSpace(match[1])
	if allowedTargets[target] {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka ma WantedBy=" + target + " spoza typowej listy celów.",
		Fix:     "Użyj multi-user.target, timers.target, sockets.target, paths.target, network-online.target, default.target, graphical.target albo sysinit.target.",
	}}
}

func init() { registry.Register(rule{}) }
