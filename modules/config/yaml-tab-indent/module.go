// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package yamltabindent implements config.yaml-tab-indent.
package yamltabindent

import (
	"fmt"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.yaml-tab-indent",
		Title:       "Plik YAML nie używa znaku tabulacji w wcięciach.",
		Standard:    "Specyfikacja YAML 1.2.2 (rozdz. 6.1): wcięcia składają się wyłącznie ze spacji; znak tabulacji w wcięciu jest błędem.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.YAML},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	var results []module.Result
	for index, line := range strings.Split(text, "\n") {
		if !hasTabInIndent(line) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Wiersz %d zaczyna się wcięciem z tabulacji.", index+1),
			Fix:     "Zamień tabulację na spacje; standard YAML dopuszcza wyłącznie spacje w wcięciach.",
			Line:    index + 1,
		})
		if len(results) == 5 {
			break
		}
	}
	return results
}

// hasTabInIndent sprawdza, czy wiersz zaczyna się od sekwencji białych znaków
// zawierającej tabulator w dowolnej pozycji wcięcia (nie tylko na początku).
func hasTabInIndent(line string) bool {
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\t':
			return true
		case ' ':
			continue
		default:
			return false
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
