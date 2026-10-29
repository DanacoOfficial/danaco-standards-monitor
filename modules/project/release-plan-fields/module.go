// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package releaseplanfields implements project.release-plan-fields.
package releaseplanfields

import (
	"bytes"
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var planPath = regexp.MustCompile(`/environments/[^/]+/plan\.json$`)

var requiredFields = []string{"version", "stages", "rollback_strategy", "artifacts"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "project.release-plan-fields",
		Title:       "Plan wdrożenia environments/<etap>/plan.json ma wymagane pola.",
		Standard:    "Standard projektów Danaco: plan wdrożenia niesie wersję, listę etapów, strategię cofnięcia i listę artefaktów; brakujące pole blokuje weryfikację `deploy --check`.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !planPath.MatchString(ctx.Event.Object.Path) || path.Base(ctx.Event.Object.Path) != "plan.json" {
		return nil
	}
	text, _ := ctx.Content()
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return []module.Result{{
			Message: "Plan wdrożenia " + ctx.Event.Object.Path + " jest pusty.",
			Fix:     "Zapisz plan jako obiekt JSON z polami version (wersja semantyczna), stages (lista etapów), rollback_strategy (nazwa strategii), artifacts (lista z SHA-256).",
		}}
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		return []module.Result{{
			Message: "Plan wdrożenia " + ctx.Event.Object.Path + " nie jest poprawnym JSON (" + err.Error() + ").",
			Fix:     "Zapisz plan jako obiekt JSON z polami version, stages, rollback_strategy, artifacts; dołącz schemat dsm.plan/1.",
		}}
	}
	var missing []string
	for _, field := range requiredFields {
		value, ok := decoded[field]
		if !ok || isNullValue(value) {
			missing = append(missing, field)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Plan wdrożenia " + ctx.Event.Object.Path + " " + missingWording(missing) + ": " + strings.Join(missing, ", ") + ".",
		Fix:     "Uzupełnij plan o wymagane pola: version (wersja semantyczna), stages (lista obiektów), rollback_strategy (nazwa strategii cofnięcia), artifacts (lista z SHA-256).",
	}}
}

func missingWording(missing []string) string {
	if len(missing) == 1 {
		return "nie ma pola"
	}
	return "nie ma pól"
}

func isNullValue(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func init() { registry.Register(rule{}) }
