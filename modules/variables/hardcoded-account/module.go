// Package hardcodedaccount implements variables.hardcoded-account.
package hardcodedaccount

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
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	var results []module.Result
	for _, account := range ctx.Manifest.Accounts {
		if account.Role == "official" {
			continue
		}
		pattern := regexp.MustCompile(`["'\x60]` + regexp.QuoteMeta(account.Name) + `["'\x60]`)
		current := pattern.FindAllStringIndex(text, -1)
		if len(current) == 0 || len(current) <= len(pattern.FindAllStringIndex(previous, -1)) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Kod zawiera literał nazwy konta %q (%d wystąpień).", account.Name, len(current)),
			Fix:     "Pobierz nazwę konta ze zmiennej środowiska albo z konfiguracji wskazanej w manifeście serwera.",
			Line:    textutil.LineOf(text, current[0][0]),
		})
	}
	// Podpowiedź dla zwykłych napisów bez cudzysłowów (np. w ścieżkach): jedno dopasowanie na nazwę konta.
	for _, account := range ctx.Manifest.Accounts {
		if account.Role == "official" {
			continue
		}
		if !strings.Contains(text, account.Name) || strings.Contains(previous, account.Name) {
			continue
		}
		if hasQuotedFinding(results, account.Name) {
			continue
		}
		line := textutil.LineOf(text, strings.Index(text, account.Name))
		results = append(results, module.Result{
			Message: fmt.Sprintf("Nazwa konta %s pojawia się w pliku kodu w wierszu %d.", account.Name, line),
			Fix:     "Odczytuj nazwę konta ze zmiennej środowiska albo z manifestu serwera, nie wpisuj jej literału.",
			Line:    line,
		})
	}
	return results
}

func hasQuotedFinding(results []module.Result, name string) bool {
	for _, r := range results {
		if strings.Contains(r.Message, `"`+name+`"`) {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
