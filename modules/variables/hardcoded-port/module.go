// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodedport implements variables.hardcoded-port.
package hardcodedport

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

var portAssignment = regexp.MustCompile(`(?i)\b(port|PORT)\s*[:=]\s*([0-9]{1,5})\b`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-port",
		Title:       "Kod nie przypisuje portu numerycznym literałem; port pochodzi z konfiguracji.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno. Rejestr portów prowadzi plik ports.tsv w konfiguracji serwera.",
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
	var results []module.Result
	for _, match := range portAssignment.FindAllStringSubmatchIndex(text, -1) {
		value := text[match[4]:match[5]]
		if value == "0" || value == "80" || value == "443" {
			continue
		}
		snippet := text[match[0]:match[1]]
		if strings.Contains(previous, snippet) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Przypisanie portu literałem %s w wierszu %d.", value, textutil.LineOf(text, match[0])),
			Fix:     "Odczytuj port ze zmiennej środowiska albo z rejestru portów serwera (ports.tsv) wskazanego w manifeście.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
