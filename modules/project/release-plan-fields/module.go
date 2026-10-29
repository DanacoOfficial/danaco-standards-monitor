// Package releaseplanfields implements project.release-plan-fields.
package releaseplanfields

import (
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

// requiredFields definiuje pola planu wdrożenia Danaco.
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
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		return []module.Result{{
			Message: "Plan wdrożenia " + ctx.Event.Object.Path + " nie jest poprawnym JSON (" + err.Error() + ").",
			Fix:     "Zapisz plan jako obiekt JSON z polami version, stages, rollback_strategy, artifacts; dołącz schemę dsm.plan/1.",
		}}
	}
	var missing []string
	for _, field := range requiredFields {
		if _, ok := decoded[field]; !ok {
			missing = append(missing, field)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Plan wdrożenia " + ctx.Event.Object.Path + " nie ma pól: " + strings.Join(missing, ", ") + ".",
		Fix:     "Uzupełnij plan o wymagane pola: version (semwer), stages (lista obiektów), rollback_strategy (nazwa), artifacts (lista z SHA-256).",
	}}
}

func init() { registry.Register(rule{}) }
