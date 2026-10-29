// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package polishmemberidentifier implements naming.polish-member-identifier.
package polishmemberidentifier

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/data"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var identifier = regexp.MustCompile(`\b([a-zA-Z_$][a-zA-Z0-9_$]{2,})\b`)

const maxFindingsCount = 10

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.polish-member-identifier",
		Title:       "Identyfikator w kodzie nie zawiera członu polskiego z wykazu polish-name-members.",
		Standard:    "Standard nazw Danaco (nazwy techniczne po angielsku; wykaz polish-name-members.tsv; słownik pojęć rozdz. 10).",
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
	previous := map[string]bool{}
	if ctx.Event.Object.PreviousContent != nil {
		for _, match := range identifier.FindAllString(*ctx.Event.Object.PreviousContent, -1) {
			previous[strings.ToLower(match)] = true
		}
	}
	polish := data.PolishNameMembers()
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range identifier.FindAllStringIndex(text, -1) {
		token := text[match[0]:match[1]]
		lower := strings.ToLower(token)
		if seen[lower] || previous[lower] {
			continue
		}
		for _, member := range textutil.NameMembers(token) {
			if _, ok := polish[member]; !ok {
				continue
			}
			seen[lower] = true
			results = append(results, module.Result{
				Message: fmt.Sprintf("Identyfikator %s zawiera człon polski „%s” w wierszu %d.", token, member, textutil.LineOf(text, match[0])),
				Fix:     "Zmień nazwę identyfikatora na angielską opisującą funkcję; wskazówki w rules/glossary.md (rozdz. 10) i rules/rename-map.tsv.",
				Line:    textutil.LineOf(text, match[0]),
			})
			break
		}
		if len(results) == maxFindingsCount {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
