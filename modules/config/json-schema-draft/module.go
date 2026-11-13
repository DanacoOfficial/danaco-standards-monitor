// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package jsonschemadraft implements config.json-schema-draft.
package jsonschemadraft

import (
	"encoding/json"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var currentDrafts = map[string]bool{
	"https://json-schema.org/draft/2020-12/schema": true,
	"https://json-schema.org/draft/2019-09/schema": true,
}

var deprecatedDrafts = map[string]string{
	"http://json-schema.org/draft-04/schema#":  "draft-04 (2013)",
	"http://json-schema.org/draft-06/schema#":  "draft-06 (2017)",
	"http://json-schema.org/draft-07/schema#":  "draft-07 (2019)",
	"https://json-schema.org/draft-07/schema#": "draft-07 (2019)",
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "config.json-schema-draft",
		Title: "Plik `*.schema.json` używa aktualnej edycji JSON Schema (2020-12 lub 2019-09).",
		Standard: "JSON Schema 2020-12 (https://json-schema.org/draft/2020-12/release-notes); " +
			"pole `$schema` wskazuje aktualną edycję. Edycje draft-04/06/07 są schodzące.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if !strings.HasSuffix(path, ".schema.json") && !strings.HasSuffix(path, ".schema.yaml") {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var spec map[string]any
	if err := json.Unmarshal([]byte(text), &spec); err != nil {
		return nil
	}
	raw, ok := spec["$schema"].(string)
	if !ok || raw == "" {
		return []module.Result{{
			Message: "Plik `*.schema.json` nie ma pola `$schema` — JSON Schema 2020-12 Core § 8.1.",
			Fix:     "Dopisz jako pierwsze pole: `\"$schema\": \"https://json-schema.org/draft/2020-12/schema\"`.",
		}}
	}
	if label, deprecated := deprecatedDrafts[raw]; deprecated {
		return []module.Result{{
			Message: "Plik używa schodzącej edycji JSON Schema: " + label + ".",
			Fix:     "Zmień na `\"$schema\": \"https://json-schema.org/draft/2020-12/schema\"`.",
		}}
	}
	if !currentDrafts[raw] {
		return []module.Result{{
			Message: "Pole `$schema: " + raw + "` nie jest aktualną edycją JSON Schema (2020-12 ani 2019-09).",
			Fix:     "Ustaw `$schema` na jedną z aktualnych edycji.",
		}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
