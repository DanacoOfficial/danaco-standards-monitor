// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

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
var fenceLine = regexp.MustCompile("^(?:[ ]{0,3})(`{3,}|~{3,})")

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
	for _, name := range sectionNamesOutsideCode(text) {
		present[strings.ToLower(name)] = true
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

// sectionNamesOutsideCode zwraca listę nazw sekcji `## <nazwa>` z pominięciem fenced code blocks.
func sectionNamesOutsideCode(text string) []string {
	var names []string
	inside := false
	for _, line := range strings.Split(text, "\n") {
		if fenceLine.MatchString(line) {
			inside = !inside
			continue
		}
		if inside {
			continue
		}
		if match := sectionHeader.FindStringSubmatch(line); match != nil {
			names = append(names, strings.TrimRight(strings.TrimSpace(match[1]), "#: "))
		}
	}
	return names
}

func init() { registry.Register(rule{}) }
