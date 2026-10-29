// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package envfileform implements config.env-file-form.
package envfileform

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	validEnvLine        = regexp.MustCompile(`^[A-Z][A-Z0-9_]*=`)
	spaceAfterAssigment = regexp.MustCompile(`^[A-Z][A-Z0-9_]*=[ \t]`)
)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.env-file-form",
		Title:       "Plik .env zawiera wyłącznie komentarze i wiersze NAME=VALUE z nazwą w UPPER_SNAKE_CASE.",
		Standard:    "Konwencja Danaco: zmienne środowiskowe zapisujemy UPPER_SNAKE_CASE; plik `.env` jest spójny, bez spacji wokół `=` ani prefiksu `export`.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !isEnvFile(ctx.Event.Object.Path) {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Wiersz %d pliku .env zaczyna się od białego znaku; wiersz NAME=VALUE nie ma wcięcia.", i+1),
				Fix:     "Usuń wcięcie z wiersza; wartości rozciągaj znakami ucieczki, nie białymi znakami.",
				Line:    i + 1,
			})
		}
		if strings.HasPrefix(trimmed, "export ") || strings.HasPrefix(trimmed, "export\t") {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Wiersz %d pliku .env zaczyna się od `export`; plik .env jest obiektem konfiguracji, nie skryptem powłoki.", i+1),
				Fix:     "Zapisz NAME=VALUE bez prefiksu `export`; narzędzia (dotenv, systemd) odczytują plik same.",
				Line:    i + 1,
			})
		}
		if !validEnvLine.MatchString(line) {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Wiersz %d pliku .env nie trzyma formy NAME=VALUE z nazwą w UPPER_SNAKE_CASE.", i+1),
				Fix:     "Zapisz nazwę zmiennej samymi wielkimi literami ASCII, cyframi i znakiem `_`; wartość oddziel znakiem `=` bez spacji.",
				Line:    i + 1,
			})
		} else if spaceAfterAssigment.MatchString(line) {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Wiersz %d pliku .env ma biały znak po `=`; forma to NAME=VALUE bez spacji ani tabulatora.", i+1),
				Fix:     "Przykleź wartość bezpośrednio do `=`; wartości z białymi znakami zapisz w cudzysłowach.",
				Line:    i + 1,
			})
		}
		if len(results) >= maxFindings {
			break
		}
	}
	return results
}

func isEnvFile(filePath string) bool {
	base := path.Base(filePath)
	return base == ".env" || strings.HasPrefix(base, ".env.")
}

func init() { registry.Register(rule{}) }
