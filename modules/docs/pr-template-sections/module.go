// Package prtemplatesections implements docs.pr-template-sections.
package prtemplatesections

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var sectionHeader = regexp.MustCompile(`^##\s+(.+?)[[:space:]]*$`)

var requiredSections = []string{"Cel", "Zmiana", "Dowody", "Lista kontrolna"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.pr-template-sections",
		Title:       "Szablon pull requestu ma sekcje Cel, Zmiana, Dowody, Lista kontrolna.",
		Standard:    "Standard pull requestów Danaco: każdy PR opisuje cel, zmianę i dowody wykonania; szablon .github/PULL_REQUEST_TEMPLATE.md ustawia te sekcje.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !strings.HasSuffix(ctx.Event.Object.Path, "/.github/PULL_REQUEST_TEMPLATE.md") &&
		ctx.Info.Base != "PULL_REQUEST_TEMPLATE.md" {
		return nil
	}
	text, _ := ctx.Content()
	present := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if match := sectionHeader.FindStringSubmatch(line); match != nil {
			present[strings.ToLower(strings.TrimRight(match[1], ":"))] = true
		}
	}
	var missing []string
	for _, name := range requiredSections {
		if !present[strings.ToLower(name)] {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Szablon pull requestu nie zawiera sekcji: " + strings.Join(missing, ", ") + ".",
		Fix:     "Dopisz sekcje w kolejności: Cel, Zmiana, Dowody, Lista kontrolna.",
	}}
}

func init() { registry.Register(rule{}) }
