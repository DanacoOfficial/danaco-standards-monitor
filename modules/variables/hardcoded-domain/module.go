// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodeddomain implements variables.hardcoded-domain.
package hardcodeddomain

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

var domainPattern = regexp.MustCompile(`(?i)\b(?:danaco[a-z0-9-]*|e-kancelaria|lexarena|lex-instytucje|kancelaria)\.(?:pl|com|org|app|io|net|dev|eu|cloud|ai|me|biz|info|co\.uk)\b`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-domain",
		Title:       "Kod nie zawiera nazw domen Danaco wpisanych na sztywno; nazwy pochodzą z konfiguracji.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno. Nazwy domen (danaco-group.pl, e-kancelaria.app, …) są w konfiguracji usługi.",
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
	currentHits := countByDomain(text)
	previousHits := countByDomain(previous)
	var results []module.Result
	for domain, count := range currentHits {
		if count <= previousHits[domain] {
			continue
		}
		idx := domainPattern.FindStringIndex(text)
		line := 0
		if idx != nil {
			line = textutil.LineOf(text, idx[0])
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Nazwa domeny %q wpisana na sztywno (%d wystąpień, poprzednio %d).", domain, count, previousHits[domain]),
			Fix:     "Odczytuj nazwę domeny ze zmiennej środowiska albo z konfiguracji usługi; manifest wskazuje adresy pod kluczem network.",
			Line:    line,
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func countByDomain(text string) map[string]int {
	out := map[string]int{}
	for _, match := range domainPattern.FindAllString(text, -1) {
		key := textutil.Fold(match)
		out[key]++
	}
	return out
}

func init() { registry.Register(rule{}) }
