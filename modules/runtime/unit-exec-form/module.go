// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitexecform implements runtime.unit-exec-form.
package unitexecform

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var execLine = regexp.MustCompile(`(?m)^(ExecStart|ExecStartPre|ExecStartPost|ExecStop|ExecReload)\s*=\s*([^\n]*)$`)

// absolutePrefix usuwa opcjonalny prefiks „-” albo „@” z wartości ExecStart.
var absolutePrefix = regexp.MustCompile(`^[\-@+!:]{0,3}`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "runtime.unit-exec-form",
		Title:       "Wartość Exec* jednostki systemd zaczyna się od ścieżki bezwzględnej.",
		Standard:    "Standard jednostek systemd Danaco: Exec* wskazuje program ścieżką bezwzględną (systemd.service(5) wymaga wartości absolutnej).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	var results []module.Result
	for _, match := range execLine.FindAllStringSubmatchIndex(text, -1) {
		key := text[match[2]:match[3]]
		value := strings.TrimSpace(text[match[4]:match[5]])
		trimmed := strings.TrimLeft(value, "-@+!:")
		trimmed = strings.TrimPrefix(trimmed, absolutePrefix.FindString(trimmed))
		if trimmed == "" || strings.HasPrefix(trimmed, "/") {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wartość %s nie zaczyna się od ścieżki bezwzględnej: %q.", key, value),
			Fix:     "Podaj pełną ścieżkę programu zaczynającą się od /; prefiksy sterujące „-”, „@”, „+”, „!”, „:” są dopuszczone przed ścieżką.",
			Line:    textutil.LineOf(text, match[0]),
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
