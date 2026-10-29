// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package readmesectionsorder implements docs.readme-sections-order.
package readmesectionsorder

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

var expectedOrder = []string{"Cel", "Kto korzysta", "Wykaz", "Sprzątanie"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.readme-sections-order",
		Title:       "Sekcje README.md są w kolejności Cel, Kto korzysta, Wykaz, Sprzątanie.",
		Standard:    "Standard README Danaco: kolejność sekcji ułatwia porównywanie dokumentów katalogów i projektów.",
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
	var order []string
	inside := false
	for _, line := range strings.Split(text, "\n") {
		if fenceLine.MatchString(line) {
			inside = !inside
			continue
		}
		if inside {
			continue
		}
		match := sectionHeader.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		name := strings.TrimRight(strings.TrimSpace(match[1]), "#: ")
		if contains(expectedOrder, name) {
			order = append(order, name)
		}
	}
	position := 0
	for _, name := range order {
		expected := indexOf(expectedOrder, name)
		if expected < position {
			return []module.Result{{
				Message: "Sekcja README.md „" + name + "” występuje przed sekcją ze wcześniejszej pozycji.",
				Fix:     "Ułóż sekcje w kolejności: " + strings.Join(expectedOrder, ", ") + ".",
			}}
		}
		position = expected
	}
	return nil
}

func contains(list []string, name string) bool {
	for _, item := range list {
		if item == name {
			return true
		}
	}
	return false
}

func indexOf(list []string, name string) int {
	for i, item := range list {
		if item == name {
			return i
		}
	}
	return -1
}

func init() { registry.Register(rule{}) }
