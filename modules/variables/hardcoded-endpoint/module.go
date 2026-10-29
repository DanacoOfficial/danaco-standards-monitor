// Package hardcodedendpoint implements variables.hardcoded-endpoint.
package hardcodedendpoint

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

var endpoint = regexp.MustCompile(`\b((?:(?:[0-9]{1,3}\.){3}[0-9]{1,3})|(?:https?|ws|wss|tcp|unix):\/\/[^\s"'\x60]+):?([0-9]{1,5})?\b`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-endpoint",
		Title:       "Kod nie zawiera adresów usług wpisanych na sztywno; adresy pochodzą z konfiguracji.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno.",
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
	for _, match := range endpoint.FindAllStringIndex(text, -1) {
		value := text[match[0]:match[1]]
		if strings.HasPrefix(value, "127.") || strings.HasPrefix(value, "0.0.0") || strings.HasPrefix(value, "255.255") {
			continue
		}
		if strings.Contains(previous, value) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Adres usługi %q jest wpisany na sztywno (wiersz %d).", value, textutil.LineOf(text, match[0])),
			Fix:     "Odczytuj adres ze zmiennej środowiska albo z konfiguracji wskazanej w manifeście serwera (sekcja network).",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
