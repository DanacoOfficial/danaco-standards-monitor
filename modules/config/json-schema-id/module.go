// Package jsonschemaid implements config.json-schema-id.
package jsonschemaid

import (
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
		Title:       "Plik schematu JSON wskazuje wersję specyfikacji przez pole $schema.",
		Standard:    "JSON Schema (draft 2020-12 albo nowszy): plik schematu zawiera pole `$schema` z URL specyfikacji, dzięki czemu walidatory wiedzą, który dialekt zastosować.",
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
	if strings.Contains(text, "\"$schema\"") {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Info.Base + " nie wskazuje wersji specyfikacji pola $schema.",
		Fix:     "Dodaj na początku pole: \"$schema\": \"https://json-schema.org/draft/2020-12/schema\".",
	}}
}

func init() { registry.Register(rule{}) }
