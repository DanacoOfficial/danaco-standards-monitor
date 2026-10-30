// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package pep8linelength implements code-text.pep8-line-length.
package pep8linelength

import (
	"strconv"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const (
	hardLimit = 99
	softLimit = 79
	maxReport = 5
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "code-text.pep8-line-length",
		Title: "Plik Python ma linie o długości powyżej 99 znaków — PEP 8.",
		Standard: "PEP 8 (https://peps.python.org/pep-0008/) sekcja Maximum Line Length: " +
			"limit 79 znaków (soft) albo 99 znaków (hard) dla kodu. Komentarze i docstringi 72.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Python},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	for i, line := range strings.Split(text, "\n") {
		length := len([]rune(line))
		if length > hardLimit {
			results = append(results, module.Result{
				Message: "Linia " + strconv.Itoa(i+1) + " ma " + strconv.Itoa(length) + " znaków — PEP 8 limit twardy 99.",
				Fix:     "Rozbij linię: wyodrębnij zmienną pomocniczą, nawias ciągły, albo kontynuacja `\\` na końcu linii.",
				Line:    i + 1,
			})
			if len(results) >= maxReport {
				return results
			}
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
