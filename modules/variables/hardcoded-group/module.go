// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodedgroup implements variables.hardcoded-group.
package hardcodedgroup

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

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-group",
		Title:       "Kod nie zawiera nazw grup użytkowników wpisanych na sztywno; nazwy pochodzą z manifestu.",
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
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	var results []module.Result
	for _, name := range ctx.Manifest.Groups {
		pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
		current := pattern.FindAllStringIndex(text, -1)
		if len(current) == 0 || len(current) <= len(pattern.FindAllStringIndex(previous, -1)) {
			continue
		}
		line := textutil.LineOf(text, current[0][0])
		results = append(results, module.Result{
			Message: fmt.Sprintf("Nazwa grupy %s pojawia się w pliku kodu w wierszu %d (%d wystąpień).", name, line, len(current)),
			Fix:     "Odczytuj nazwę grupy ze zmiennej środowiska albo z manifestu serwera, nie wpisuj jej literału.",
			Line:    line,
		})
	}
	return results
}

func (rule) deduplicate(parts []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range parts {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

var _ = strings.ToLower // zachowujemy import strings na przyszłe rozszerzenia

func init() { registry.Register(rule{}) }
