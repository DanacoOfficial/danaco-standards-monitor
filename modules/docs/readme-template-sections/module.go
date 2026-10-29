// Package readmetemplatesections implements docs.readme-template-sections.
package readmetemplatesections

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var sectionHeader = regexp.MustCompile(`^##[[:space:]]+(.+?)[[:space:]]*$`)

var requiredSections = []string{"Cel", "Kto korzysta", "Wykaz", "Sprzątanie"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.readme-template-sections",
		Title:       "README.md ma sekcje Cel, Kto korzysta, Wykaz, Sprzątanie.",
		Standard:    "Standard README Danaco (sekcje obowiązkowe wzorca README; projekty i katalogi mają tę samą strukturę opisu).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Base != "README.md" {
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
		Message: "README.md nie zawiera sekcji wzorca: " + strings.Join(missing, ", ") + ".",
		Fix:     "Dopisz brakujące sekcje w kolejności: Cel, Kto korzysta, Wykaz, Sprzątanie.",
	}}
}

func init() { registry.Register(rule{}) }
