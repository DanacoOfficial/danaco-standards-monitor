// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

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

// footerPrefixes zbiera stopki rozpoznawane w ostatnim bloku komunikatu commita.
var footerPrefixes = []string{"Co-Authored-By:", "Signed-off-by:", "Refs:", "Closes:", "Reviewed-by:", "Fixes:"}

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
	footerStart := footerBlockStart(lines)
	var results []module.Result
	for i := 2; i < len(lines); i++ {
		if i >= footerStart {
			break
		}
		length := utf8.RuneCountInString(lines[i])
		if length <= limit {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wiersz %d komunikatu commita ma %d znaków (limit %d).", i+1, length, limit),
			Fix:     "Zawiń ciało komunikatu commita na 72 znakach; wiersze stopki (Co-Authored-By, Signed-off-by, Refs, Closes) są pomijane.",
			Line:    i + 1,
		})
		if len(results) == 3 {
			break
		}
	}
	return results
}

// footerBlockStart zwraca indeks pierwszego wiersza końcowego bloku stopki;
// stopka to zwarty blok wierszy z prefiksami z footerPrefixes, poprzedzony pustym wierszem
// albo zaczynający się od początku ciała.
func footerBlockStart(lines []string) int {
	if len(lines) == 0 {
		return 0
	}
	i := len(lines) - 1
	for i >= 0 && lines[i] == "" {
		i--
	}
	start := i + 1
	for i >= 0 && isFooterLine(lines[i]) {
		start = i
		i--
	}
	if start == len(lines) || (start > 0 && lines[start-1] != "") {
		return len(lines)
	}
	return start
}

func isFooterLine(line string) bool {
	for _, prefix := range footerPrefixes {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
