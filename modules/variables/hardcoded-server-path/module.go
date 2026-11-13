// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodedserverpath implements variables.hardcoded-server-path.
package hardcodedserverpath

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
		ID:          "variables.hardcoded-server-path",
		Title:       "Kod nie zawiera ścieżek serwera wpisanych na sztywno; ścieżki pochodzą ze zmiennych albo manifestu.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerach, nie ma wartości środowiskowych wpisanych na sztywno.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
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
	for _, root := range ctx.Manifest.AllRoots() {
		pattern := regexp.MustCompile(regexp.QuoteMeta(strings.TrimSuffix(root, "/")) + `(/|["'\x60\s]|$)`)
		current := pattern.FindAllStringIndex(text, -1)
		if len(current) == 0 || len(current) <= len(pattern.FindAllStringIndex(previous, -1)) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Kod zawiera ścieżkę serwera %s wpisaną na sztywno (%d wystąpień).", root, len(current)),
			Fix:     "Pobierz ścieżkę ze zmiennej środowiska albo z konfiguracji opisanej w manifeście serwera.",
			Line:    textutil.LineOf(text, current[0][0]),
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
