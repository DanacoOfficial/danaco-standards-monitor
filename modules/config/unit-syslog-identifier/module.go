// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitsyslogidentifier implements config.unit-syslog-identifier.
package unitsyslogidentifier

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
	syslogLine     = regexp.MustCompile(`(?m)^SyslogIdentifier\s*=`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-syslog-identifier",
		Title:       "Jednostka danaco-*.service ustawia SyslogIdentifier.",
		Standard:    "Standard dzienników Danaco: wpisy jednostki w dzienniku są oznaczone czytelnym identyfikatorem (SyslogIdentifier); dzięki temu `journalctl -t <identyfikator>` daje widok dziennika jednostki.",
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
	if !serviceSection.MatchString(text) {
		return nil
	}
	if syslogLine.MatchString(text) {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka " + ctx.Info.Base + " nie ustawia SyslogIdentifier.",
		Fix:     "Dodaj w sekcji [Service] linię: SyslogIdentifier=<identyfikator> (najczęściej skrót nazwy jednostki bez prefiksu danaco-).",
	}}
}

func init() { registry.Register(rule{}) }
