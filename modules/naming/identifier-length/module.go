// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package identifierlength implements naming.identifier-length.
package identifierlength

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var identifier = regexp.MustCompile(`\b([a-zA-Z_$][a-zA-Z0-9_$]{48,})\b`)

const (
	limit       = 48
	maxFindings = 5
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.identifier-length",
		Title:       "Identyfikator w kodzie ma najwyżej 48 znaków.",
		Standard:    "Standard nazw Danaco: identyfikator jest czytelny w jednym wierszu kodu; dłuższe nazwy zdradzają brak podziału odpowiedzialności.",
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
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range identifier.FindAllStringIndex(text, -1) {
		token := text[match[0]:match[1]]
		lower := strings.ToLower(token)
		if seen[lower] || previous[lower] {
			continue
		}
		seen[lower] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Identyfikator %s ma %d znaków (limit %d) w wierszu %d.", token, utf8.RuneCountInString(token), limit, textutil.LineOf(text, match[0])),
			Fix:     "Podziel odpowiedzialność na mniejsze elementy albo wyodrębnij typ opisujący powtarzający się fragment nazwy.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
