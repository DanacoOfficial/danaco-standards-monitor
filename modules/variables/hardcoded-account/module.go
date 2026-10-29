// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodedaccount implements variables.hardcoded-account.
package hardcodedaccount

import (
	"fmt"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-account",
		Title:       "Kod nie zawiera nazw kont serwera wpisanych na sztywno; nazwy pochodzą z manifestu.",
		Standard:    "Zasada: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno (decyzja Danaco Official z 29.10.2026).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP,
			},
		}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	textFold := textutil.Fold(text)
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = textutil.Fold(*ctx.Event.Object.PreviousContent)
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, account := range ctx.Manifest.Accounts {
		if account.Role == "official" || seen[account.Name] {
			continue
		}
		seen[account.Name] = true
		nameFold := textutil.Fold(account.Name)
		quoted := regexp.MustCompile(`["'\x60]` + regexp.QuoteMeta(nameFold) + `["'\x60]`)
		currentQuoted := len(quoted.FindAllString(textFold, -1))
		previousQuoted := len(quoted.FindAllString(previous, -1))
		if currentQuoted > previousQuoted {
			idx := firstMatchIndex(quoted, textFold)
			results = append(results, module.Result{
				Message: fmt.Sprintf("Kod zawiera literał nazwy konta %q (%d wystąpień, poprzednio %d).", account.Name, currentQuoted, previousQuoted),
				Fix:     "Pobierz nazwę konta ze zmiennej środowiska albo z konfiguracji wskazanej w manifeście serwera.",
				Line:    textutil.LineOf(text, idx),
			})
			continue
		}
		bare := regexp.MustCompile(`\b` + regexp.QuoteMeta(nameFold) + `\b`)
		currentBare := len(bare.FindAllString(textFold, -1))
		previousBare := len(bare.FindAllString(previous, -1))
		if currentBare > previousBare {
			idx := firstMatchIndex(bare, textFold)
			results = append(results, module.Result{
				Message: fmt.Sprintf("Nazwa konta %s pojawia się w pliku kodu (%d wystąpień, poprzednio %d).", account.Name, currentBare, previousBare),
				Fix:     "Odczytuj nazwę konta ze zmiennej środowiska albo z manifestu serwera, nie wpisuj jej literału.",
				Line:    textutil.LineOf(text, idx),
			})
		}
	}
	return results
}

func firstMatchIndex(re *regexp.Regexp, text string) int {
	loc := re.FindStringIndex(text)
	if loc == nil {
		return 0
	}
	return loc[0]
}

func init() { registry.Register(rule{}) }
