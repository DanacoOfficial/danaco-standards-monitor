// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package polishmemberfilename implements naming.polish-member-filename.
package polishmemberfilename

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/data"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.polish-member-filename",
		Title:       "Nazwa pliku nie zawiera członu polskiego z wykazu polish-name-members.",
		Standard:    "Standard nazw Danaco (nazwy techniczne po angielsku; wykaz polish-name-members.tsv, słownik pojęć rozdz. 10).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := strings.TrimSuffix(ctx.Info.Base, "."+ctx.Info.Ext)
	members := textutil.NameMembers(textutil.Fold(name))
	polish := data.PolishNameMembers()
	seen := map[string]bool{}
	var findings []string
	for _, member := range members {
		if _, ok := polish[member]; ok && !seen[member] {
			seen[member] = true
			findings = append(findings, member)
		}
	}
	if len(findings) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Nazwa pliku " + ctx.Info.Base + " zawiera człon polski: " + strings.Join(findings, ", ") + ".",
		Fix:     "Nadaj nazwę po angielsku opisującą funkcję pliku; wskazówki w rules/glossary.md (rozdz. 10) i rules/rename-map.tsv.",
	}}
}

func init() { registry.Register(rule{}) }
