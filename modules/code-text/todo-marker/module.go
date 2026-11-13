// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package todomarker implements code-text.todo-marker.
package todomarker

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

var marker = regexp.MustCompile(`\b(TODO|FIXME|XXX|HACK|WIP|KLUDGE)\b`)

const maxFindingsCount = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.todo-marker",
		Title:       "Komentarz w kodzie nie zawiera znacznika niedokończonej pracy (TODO, FIXME, XXX, HACK, WIP, KLUDGE).",
		Standard:    "Skill engineering-discipline: zakaz zakomentowanego kodu i śladów pracy w toku; dowód niedokończenia należy do planu, nie do pliku.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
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
	previousMarkers := map[string]bool{}
	for _, c := range sourcetext.Comments(ctx.Info.FileType, previous) {
		previousMarkers[strings.TrimSpace(c.Text)] = true
	}
	var results []module.Result
	for _, c := range sourcetext.Comments(ctx.Info.FileType, text) {
		cleaned := strings.TrimSpace(c.Text)
		if cleaned == "" || previousMarkers[cleaned] {
			continue
		}
		match := marker.FindString(cleaned)
		if match == "" {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Komentarz w wierszu %d zawiera znacznik %s.", c.Line, match),
			Fix:     "Usuń znacznik: pracę do wykonania wpisz do planu albo do zadania w rejestrze zadań, nie do komentarza w kodzie.",
			Line:    c.Line,
		})
		if len(results) == maxFindingsCount {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
