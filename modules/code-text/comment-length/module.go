// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commentlength implements code-text.comment-length.
package commentlength

import (
	"fmt"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// Limit is the maximum number of characters of one comment block.
const Limit = 350

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.comment-length",
		Title:       "Pojedynczy komentarz w kodzie ma najwyżej 350 znaków.",
		Standard:    "Skill engineering-discipline (reguły kodu produkcyjnego Danaco): pojedynczy komentarz do 350 znaków.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP, classify.CSS,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	var results []module.Result
	for _, c := range sourcetext.Comments(ctx.Info.FileType, text) {
		length := utf8.RuneCountInString(c.Text)
		if length <= Limit {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Komentarz w wierszach %d–%d ma %d znaków (limit %d).", c.Line, c.EndLine, length, Limit),
			Fix:     "Skróć komentarz do informacji, której nie widać w kodzie; opis szerszy przenieś do dokumentacji.",
			Line:    c.Line,
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
