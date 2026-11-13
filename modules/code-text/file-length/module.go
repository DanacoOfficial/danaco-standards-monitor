// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package filelength implements code-text.file-length.
package filelength

import (
	"fmt"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const limit = 2000

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.file-length",
		Title:       "Plik kodu ma najwyżej 2000 wierszy.",
		Standard:    "Skill engineering-discipline: pliki powyżej 2000 wierszy sygnalizują brak podziału odpowiedzialności i trudności w przeglądzie zmian.",
		Severity:    verdict.Warning,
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
	if text == "" {
		return nil
	}
	lines := countLines(text)
	if lines <= limit {
		return nil
	}
	return []module.Result{{
		Message: fmt.Sprintf("Plik ma %d wierszy (limit %d).", lines, limit),
		Fix:     "Podziel plik na mniejsze: wydziel typy, funkcje pomocnicze albo moduły pochodne.",
	}}
}

// countLines liczy wiersze pliku; końcowy `\n` nie dodaje pustego wiersza.
func countLines(text string) int {
	count := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		count++
	}
	return count
}

func init() { registry.Register(rule{}) }
