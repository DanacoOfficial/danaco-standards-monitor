// Package trailingwhitespace implements code-text.trailing-whitespace.
package trailingwhitespace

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

var trailing = regexp.MustCompile(`(?m)[ \t]+$`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.trailing-whitespace",
		Title:       "Nowe wiersze w pliku nie kończą się białym znakiem.",
		Standard:    "Konwencja Danaco: biały znak na końcu wiersza nic nie wnosi, zaśmieca różnice i rozstraja formatery; każdy wiersz kończy się znakiem widocznym.",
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
	previousHits := countTrailing(previous)
	var results []module.Result
	match := trailing.FindAllStringIndex(text, -1)
	if len(match) <= previousHits {
		return nil
	}
	for i := previousHits; i < len(match) && len(results) < maxFindings; i++ {
		line := textutil.LineOf(text, match[i][0])
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wiersz %d kończy się białym znakiem (spacja albo tabulator).", line),
			Fix:     "Usuń końcowe białe znaki w wierszu; włącz w edytorze reguły „trim trailing whitespace” albo uruchom formater języka.",
			Line:    line,
		})
	}
	return results
}

func countTrailing(text string) int {
	if text == "" {
		return 0
	}
	return len(trailing.FindAllString(text, -1))
}

func init() { registry.Register(rule{}) }
