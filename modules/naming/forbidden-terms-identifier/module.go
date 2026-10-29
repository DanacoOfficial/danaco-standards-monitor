// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package forbiddentermsidentifier implements naming.forbidden-terms-identifier.
package forbiddentermsidentifier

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
		ID:          "naming.forbidden-terms-identifier",
		Title:       "Identyfikator w kodzie nie zawiera członu z określeniem zakazanym w nazwach.",
		Standard:    "Wykaz określeń zakazanych (data/forbidden-terms.tsv, zasięg name i any; słownik pojęć, rozdz. 11).",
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
		members := textutil.NameMembers(token)
		for _, term := range data.ForbiddenTerms() {
			if !term.Applies(data.ScopeName) {
				continue
			}
			parts := strings.Fields(term.Term)
			if len(parts) == 0 {
				continue
			}
			found := false
			for i := 0; i+len(parts) <= len(members); i++ {
				match := true
				for j, part := range parts {
					if members[i+j] != part {
						match = false
						break
					}
				}
				if match {
					found = true
					break
				}
			}
			if !found {
				continue
			}
			seen[lower] = true
			results = append(results, module.Result{
				Message: fmt.Sprintf("Identyfikator %s zawiera zakazane określenie „%s” w wierszu %d.", token, term.Term, textutil.LineOf(text, match[0])),
				Fix:     "Nadaj identyfikatorowi nazwę opisującą funkcję; termin obowiązujący: " + term.Replacement + ".",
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
