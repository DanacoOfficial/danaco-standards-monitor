// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package mixedindentation implements code-text.mixed-indentation.
package mixedindentation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var mixedIndent = regexp.MustCompile(`^(?:\t+ | +\t)`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.mixed-indentation",
		Title:       "Wcięcia wiersza nie mieszają tabulatorów ze spacjami.",
		Standard:    "Konwencja Danaco: wiersz ma wcięcie z jednego rodzaju białych znaków (tylko tabulatory albo tylko spacje); mieszane wcięcia rozstrajają formatery i podgląd różnic.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Shell, classify.YAML, classify.JSON,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	previousCount := map[string]int{}
	if ctx.Event.Object.PreviousContent != nil {
		for _, line := range mixedLines(*ctx.Event.Object.PreviousContent) {
			previousCount[line.content]++
		}
	}
	var results []module.Result
	for _, item := range mixedLines(text) {
		if previousCount[item.content] > 0 {
			previousCount[item.content]--
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wcięcie wiersza %d miesza tabulator ze spacją.", item.line),
			Fix:     "Wybierz jeden rodzaj białych znaków do wcięcia (tabulator albo spacja) i trzymaj go spójnie w pliku; uruchom formater języka.",
			Line:    item.line,
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

type mixedHit struct {
	line    int
	content string
}

func mixedLines(text string) []mixedHit {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []mixedHit
	for i, line := range lines {
		if mixedIndent.MatchString(line) {
			out = append(out, mixedHit{line: i + 1, content: line})
		}
	}
	return out
}

func init() { registry.Register(rule{}) }
