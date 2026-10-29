// Package trailingwhitespace implements code-text.trailing-whitespace.
package trailingwhitespace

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

var trailing = regexp.MustCompile(`[ \t]+(\r?)$`)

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
	if ctx.Event.Action == event.FileEdit && ctx.Event.Object.PreviousContent == nil {
		return nil
	}
	current := trailingLines(text)
	if len(current) == 0 {
		return nil
	}
	previous := map[string]bool{}
	if ctx.Event.Object.PreviousContent != nil {
		for _, line := range trailingLines(*ctx.Event.Object.PreviousContent) {
			previous[line.content] = true
		}
	}
	var results []module.Result
	seenLines := map[int]bool{}
	for _, item := range current {
		if previous[item.content] || seenLines[item.line] {
			continue
		}
		seenLines[item.line] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wiersz %d kończy się białym znakiem (spacja albo tabulator).", item.line),
			Fix:     "Usuń końcowe białe znaki w wierszu; włącz w edytorze reguły „trim trailing whitespace” albo uruchom formater języka.",
			Line:    item.line,
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

type trailingHit struct {
	line    int
	content string
}

// trailingLines zwraca listę wierszy z białym znakiem na końcu wraz z ich numerem i pełną treścią;
// obsługuje zarówno zakończenia LF, jak i CRLF.
func trailingLines(text string) []trailingHit {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []trailingHit
	for i, line := range lines {
		if trailing.MatchString(line) {
			out = append(out, trailingHit{line: i + 1, content: line})
		}
	}
	return out
}

func init() { registry.Register(rule{}) }
