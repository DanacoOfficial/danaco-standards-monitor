// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package jsonschemaid implements config.json-schema-id.
package jsonschemaid

import (
	"bytes"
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
		ID:          "config.json-schema-id",
		Title:       "Plik schematu JSON wskazuje wersję specyfikacji przez pole $schema najwyższego poziomu.",
		Standard:    "JSON Schema (draft 2020-12 albo nowszy): plik schematu zawiera na najwyższym poziomie pole `$schema` z URL specyfikacji, dzięki czemu walidatory wiedzą, który dialekt zastosować.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !strings.HasSuffix(ctx.Info.Base, ".schema.json") {
		return nil
	}
	text, _ := ctx.Content()
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if hasTopLevelSchema(text) {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Info.Base + " nie wskazuje wersji specyfikacji polem $schema na najwyższym poziomie.",
		Fix:     "Dodaj na początku pole: \"$schema\": \"https://json-schema.org/draft/2020-12/schema\".",
	}}
}

// hasTopLevelSchema parsuje strumień JSON i sprawdza, czy w pierwszym obiekcie
// pojawia się klucz najwyższego poziomu równy "$schema".
func hasTopLevelSchema(text string) bool {
	dec := json.NewDecoder(bytes.NewReader([]byte(text)))
	first, err := dec.Token()
	if err != nil {
		return false
	}
	if delim, ok := first.(json.Delim); !ok || delim != '{' {
		return false
	}
	depth := 1
	expectKey := true
	for depth > 0 {
		token, err := dec.Token()
		if err != nil {
			return false
		}
		switch value := token.(type) {
		case json.Delim:
			switch value {
			case '{', '[':
				depth++
				expectKey = false
			case '}', ']':
				depth--
				expectKey = depth == 1
			}
		case string:
			if depth == 1 && expectKey {
				if value == "$schema" {
					return true
				}
				expectKey = false
				continue
			}
			if depth == 1 {
				expectKey = true
			}
		default:
			if depth == 1 {
				expectKey = true
			}
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
