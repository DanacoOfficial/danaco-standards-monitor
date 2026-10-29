// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package forbiddentermsname implements naming.forbidden-terms-name.
package forbiddentermsname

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
		ID:          "naming.forbidden-terms-name",
		Title:       "Nazwa pliku nie zawiera określenia zakazanego w nazwach.",
		Standard:    "Wykaz określeń zakazanych (data/forbidden-terms.tsv, zasięg name i any; słownik pojęć, rozdz. 11).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	members := textutil.NameMembers(textutil.Fold(strings.TrimSuffix(ctx.Info.Base, "."+ctx.Info.Ext)))
	var results []module.Result
	for _, term := range data.ForbiddenTerms() {
		if !term.Applies(data.ScopeName) || !containsSequence(members, strings.Fields(term.Term)) {
			continue
		}
		results = append(results, module.Result{
			Message: "Nazwa pliku " + ctx.Info.Base + " zawiera zakazane określenie „" + term.Term + "”.",
			Fix:     "Użyj terminu obowiązującego: " + term.Replacement + ". Nazwa ma wynikać z funkcji pliku.",
		})
	}
	return results
}

func containsSequence(members, sequence []string) bool {
	if len(sequence) == 0 {
		return false
	}
	for i := 0; i+len(sequence) <= len(members); i++ {
		match := true
		for j, part := range sequence {
			if members[i+j] != part {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
