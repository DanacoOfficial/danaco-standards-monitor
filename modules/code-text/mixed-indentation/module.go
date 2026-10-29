// Package mixedindentation implements code-text.mixed-indentation.
package mixedindentation

import (
	"fmt"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// mixedPrefix pasuje do wiersza, który zaczyna się od sekwencji białych znaków
// zawierającej jednocześnie tabulator i spację.
var (
	mixedTabThenSpace = regexp.MustCompile(`(?m)^\t+ `)
	mixedSpaceThenTab = regexp.MustCompile(`(?m)^ +\t`)
)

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
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	before := count(previous)
	after := countIndex(text)
	if len(after) <= before {
		return nil
	}
	var results []module.Result
	for i := before; i < len(after) && len(results) < maxFindings; i++ {
		line := textutil.LineOf(text, after[i])
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wcięcie wiersza %d miesza tabulator ze spacją.", line),
			Fix:     "Wybierz jeden rodzaj białych znaków do wcięcia (tabulator albo spacja) i trzymaj go spójnie w pliku; uruchom formater języka.",
			Line:    line,
		})
	}
	return results
}

func count(text string) int {
	return len(mixedTabThenSpace.FindAllString(text, -1)) + len(mixedSpaceThenTab.FindAllString(text, -1))
}

func countIndex(text string) []int {
	var out []int
	for _, m := range mixedTabThenSpace.FindAllStringIndex(text, -1) {
		out = append(out, m[0])
	}
	for _, m := range mixedSpaceThenTab.FindAllStringIndex(text, -1) {
		out = append(out, m[0])
	}
	return out
}

func init() { registry.Register(rule{}) }
