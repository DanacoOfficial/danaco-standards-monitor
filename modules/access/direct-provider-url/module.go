// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package directproviderurl implements access.direct-provider-url.
package directproviderurl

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

var providerURL = regexp.MustCompile(`(?i)https?://[a-z0-9.-]*(anthropic\.com|openai\.com|generativelanguage\.googleapis\.com|cohere\.ai|mistral\.ai|openrouter\.ai|together\.ai|fireworks\.ai)[^"'\x60\s]*`)

const maxFindings = 3

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.direct-provider-url",
		Title:       "Kod nie zawiera adresów dostawców modeli; wywołania modeli przechodzą przez bramę.",
		Standard:    "Zasada izolacji modelu Danaco: wywołania modeli AI przechodzą wyłącznie przez bramę API; adresy dostawców znajdują się tylko w konfiguracji bramy.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP, classify.JSON, classify.YAML, classify.TOML,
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
	for _, match := range providerURL.FindAllStringIndex(text, -1) {
		url := text[match[0]:match[1]]
		if strings.Contains(previous, url) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Kod zawiera adres dostawcy modeli %q w wierszu %d.", url, textutil.LineOf(text, match[0])),
			Fix:     "Nie wywołuj dostawców wprost; kieruj wszystkie wywołania modeli przez bramę API opisaną w manifeście serwera.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
