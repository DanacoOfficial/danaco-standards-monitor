// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitusergroup implements config.unit-user-group.
package unitusergroup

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
	sectionHeader = regexp.MustCompile(`(?m)^\[([^\]]+)\]`)
	userLine      = regexp.MustCompile(`(?m)^User\s*=\s*(\S+)`)
	groupLine     = regexp.MustCompile(`(?m)^Group\s*=\s*(\S+)`)
	typeLine      = regexp.MustCompile(`(?m)^Type\s*=\s*(\S+)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-user-group",
		Title:       "Jednostka usługi (poza Type=oneshot) ma pola User= i Group= nie-rootowe w sekcji [Service].",
		Standard:    "Standard jednostek Danaco: usługa stale działająca pracuje jako wyznaczone konto nie-root; brak User= uruchamia usługę jako root.",
		Severity:    verdict.Error,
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
	service := serviceSection(text)
	if service == "" {
		return nil
	}
	if typeMatch := typeLine.FindStringSubmatch(service); typeMatch != nil && strings.EqualFold(typeMatch[1], "oneshot") {
		return nil
	}
	userMatch := userLine.FindStringSubmatch(service)
	groupMatch := groupLine.FindStringSubmatch(service)
	var problems []string
	if userMatch == nil {
		problems = append(problems, "brak pola User")
	} else if isRootName(userMatch[1]) {
		problems = append(problems, "User="+userMatch[1]+" (konto root)")
	}
	if groupMatch == nil {
		problems = append(problems, "brak pola Group")
	} else if isRootName(groupMatch[1]) {
		problems = append(problems, "Group="+groupMatch[1]+" (grupa root)")
	}
	if len(problems) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka usługi " + ctx.Info.Base + " w sekcji [Service] ma: " + strings.Join(problems, ", ") + ".",
		Fix:     "Dopisz User=<konto> i Group=<grupa> z wyznaczonego konta nie-root; usługi stale działające nie startują jako root.",
	}}
}

// serviceSection wycina z pliku jednostki wyłącznie sekcję [Service] (bez [Install], [Unit] itd.).
func serviceSection(text string) string {
	matches := sectionHeader.FindAllStringSubmatchIndex(text, -1)
	for i, m := range matches {
		name := text[m[2]:m[3]]
		if !strings.EqualFold(name, "Service") {
			continue
		}
		start := m[1]
		end := len(text)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		return text[start:end]
	}
	return ""
}

func isRootName(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed == "root" || trimmed == "0"
}

func init() { registry.Register(rule{}) }
