// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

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

// Nagłówek ATX w stylu `## Tytuł`, `## Tytuł ##`, `## Tytuł:` — po wyodrębnieniu usuwa trailing #/space/:.
var sectionHeader = regexp.MustCompile(`^##\s+(.+)$`)

var requiredSections = []string{"Cel", "Zmiana", "Dowody", "Lista kontrolna"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.pr-template-sections",
		Title:       "Szablon pull requestu ma sekcje Cel, Zmiana, Dowody, Lista kontrolna.",
		Standard:    "Standard pull requestów Danaco: każdy PR opisuje cel, zmianę i dowody wykonania; szablon .github/PULL_REQUEST_TEMPLATE.md (albo plik w katalogu PULL_REQUEST_TEMPLATE/) ustawia te sekcje.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !isPullRequestTemplate(ctx.Event.Object.Path, ctx.Info.Base) {
		return nil
	}
	text, _ := ctx.Content()
	present := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		match := sectionHeader.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		key := strings.ToLower(strings.TrimRight(strings.TrimSpace(match[1]), "#: "))
		present[key] = true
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

// isPullRequestTemplate rozpoznaje jedno- i wielo-szablonowe lokalizacje GitHub.
func isPullRequestTemplate(path, base string) bool {
	if strings.HasSuffix(path, "/.github/PULL_REQUEST_TEMPLATE.md") || base == "PULL_REQUEST_TEMPLATE.md" {
		return true
	}
	return strings.Contains(path, "/.github/PULL_REQUEST_TEMPLATE/") && strings.HasSuffix(base, ".md")
}

func init() { registry.Register(rule{}) }
