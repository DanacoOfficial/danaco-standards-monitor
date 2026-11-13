// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodeduserhome implements variables.hardcoded-user-home.
package hardcodeduserhome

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

var homePath = regexp.MustCompile(`(?:/home/[A-Za-z0-9._-]+|/root(?:/[^"'\x60\s]*)?)`)

const maxFindings = 3

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-user-home",
		Title:       "Kod nie zawiera ścieżek /home/ ani /root/; katalog domowy pochodzi z konfiguracji.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno. Katalogi domowe kont są w podkatalogu danaco-users wskazanym przez manifest; `/home/` i `/root/` wskazują na inne systemy.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range homePath.FindAllStringIndex(text, -1) {
		value := text[match[0]:match[1]]
		if seen[value] || strings.Contains(previous, value) {
			continue
		}
		seen[value] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Kod zawiera ścieżkę katalogu domowego systemu %q w wierszu %d.", value, textutil.LineOf(text, match[0])),
			Fix:     "Odczytuj katalog domowy ze zmiennej środowiska HOME albo z pola users manifestu serwera; pod Danaco katalogi domowe są w danaco-users.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
