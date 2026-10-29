// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commentedcode implements code-text.commented-code.
package commentedcode

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// codeInComment rozpoznaje kod po charakterystycznych znakach języków programowania.
var codeInComment = regexp.MustCompile(`(?:[A-Za-z_][A-Za-z0-9_]*\s*(?:=|:=|->|=>|<-)\s*|\b(?:func|def|class|return|import|package|from|if|while|for|switch|case|try|catch)\b|\{\s*$|}\s*$|console\.log|fmt\.Print|print\s*\(|require\s*\(|include\s*\()`)

const maxFindingsCount = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.commented-code",
		Title:       "Plik kodu nie zawiera zakomentowanego kodu w komentarzach.",
		Standard:    "Skill engineering-discipline (reguły kodu produkcyjnego Danaco): zakaz zakomentowanego kodu i logów diagnostycznych.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.PHP,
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
	previousComments := map[string]bool{}
	for _, c := range sourcetext.Comments(ctx.Info.FileType, previous) {
		previousComments[strings.TrimSpace(c.Text)] = true
	}
	var results []module.Result
	for _, c := range sourcetext.Comments(ctx.Info.FileType, text) {
		cleaned := strings.TrimSpace(c.Text)
		if cleaned == "" || previousComments[cleaned] {
			continue
		}
		if !codeInComment.MatchString(cleaned) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Komentarz w wierszach %d–%d zawiera zakomentowany kod.", c.Line, c.EndLine),
			Fix:     "Usuń zakomentowany kod; poprzednią wersję odzyskasz z historii git.",
			Line:    c.Line,
		})
		if len(results) == maxFindingsCount {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
