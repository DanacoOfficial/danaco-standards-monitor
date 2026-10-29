// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package identifierbrand implements naming.identifier-brand.
package identifierbrand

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

var identifier = regexp.MustCompile(`\b([a-zA-Z_$][a-zA-Z0-9_$]{2,})\b`)

var brands = []string{
	"claude", "anthropic", "openai", "gpt", "chatgpt", "cohere", "mistral", "gemini", "bard",
	"copilot", "codestral",
}

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.identifier-brand",
		Title:       "Identyfikator w kodzie nie zawiera członu z nazwą dostawcy modeli ani produktu modeli.",
		Standard:    "Standard nazw Danaco: nazwa opisuje funkcję, nie dostawcę; nazwy dostawców (claude, anthropic, openai, gpt, cohere, mistral, gemini, …) są w konfiguracji bramy, nie w kodzie.",
		Severity:    verdict.Warning,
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
	previous := map[string]bool{}
	if ctx.Event.Object.PreviousContent != nil {
		for _, match := range identifier.FindAllString(*ctx.Event.Object.PreviousContent, -1) {
			previous[strings.ToLower(match)] = true
		}
	}
	brandSet := map[string]bool{}
	for _, b := range brands {
		brandSet[b] = true
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range identifier.FindAllStringIndex(text, -1) {
		token := text[match[0]:match[1]]
		lower := strings.ToLower(token)
		if seen[lower] || previous[lower] {
			continue
		}
		for _, member := range textutil.NameMembers(token) {
			if !brandSet[member] {
				continue
			}
			seen[lower] = true
			results = append(results, module.Result{
				Message: fmt.Sprintf("Identyfikator %s zawiera człon marki „%s” w wierszu %d.", token, member, textutil.LineOf(text, match[0])),
				Fix:     "Nazwij identyfikator po funkcji; marki dostawców trzymaj w konfiguracji bramy, nie w kodzie.",
				Line:    textutil.LineOf(text, match[0]),
			})
			break
		}
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
