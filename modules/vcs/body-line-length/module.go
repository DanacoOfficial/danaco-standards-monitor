// Package bodylinelength implements vcs.body-line-length.
package bodylinelength

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	vcs "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

const limit = 72

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.body-line-length",
		Title:       "Wiersze ciała komunikatu commita mają najwyżej 72 znaki.",
		Standard:    "Standard komunikatów commitów (Chris Beams: „The seven rules of a great Git commit message”): wiersze ciała zawijają się na 72 znakach.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := vcs.ExtractMessage(ctx.Event.Object.Command)
	lines := strings.Split(message, "\n")
	var results []module.Result
	for i := 2; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "Co-Authored-By:") || strings.HasPrefix(lines[i], "Signed-off-by:") {
			continue
		}
		length := utf8.RuneCountInString(lines[i])
		if length <= limit {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wiersz %d komunikatu commita ma %d znaków (limit %d).", i+1, length, limit),
			Fix:     "Zawiń ciało komunikatu commita na 72 znakach; wiersze stopki (Co-Authored-By, Signed-off-by) są pomijane.",
			Line:    i + 1,
		})
		if len(results) == 3 {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
