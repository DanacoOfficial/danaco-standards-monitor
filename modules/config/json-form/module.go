// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package jsonform implements config.json-form.
package jsonform

import (
	"encoding/json"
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
		ID:          "config.json-form",
		Title:       "Plik JSON ma poprawną postać syntaktyczną.",
		Standard:    "Standard plików konfiguracyjnych Danaco: pliki JSON są odczytywane bezpośrednio przez narzędzia wdrożenia i konfiguracji; niepoprawny JSON blokuje odczyt.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}
	if strings.HasSuffix(ctx.Info.Ext, "jsonl") {
		for index, line := range strings.Split(text, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			if err := jsonValid(line); err != nil {
				return []module.Result{{
					Message: "Plik JSON Lines ma niepoprawny wiersz " + decimal(index+1) + ": " + err.Error() + ".",
					Fix:     "Napraw wiersz; każda linia JSON Lines ma być samodzielnym poprawnym dokumentem JSON.",
					Line:    index + 1,
				}}
			}
		}
		return nil
	}
	if err := jsonValid(text); err != nil {
		return []module.Result{{
			Message: "Plik JSON ma niepoprawną postać: " + err.Error() + ".",
			Fix:     "Sprawdź brakujący nawias, przecinek albo cudzysłów; narzędzie jq w trybie pretty wskazuje pierwsze miejsce błędu.",
			Line:    1,
		}}
	}
	return nil
}

func jsonValid(text string) error {
	var value any
	return json.Unmarshal([]byte(text), &value)
}

func decimal(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func init() { registry.Register(rule{}) }
