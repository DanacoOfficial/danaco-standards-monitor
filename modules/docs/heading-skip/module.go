// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package headingskip implements docs.heading-skip.
package headingskip

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var atxHeader = regexp.MustCompile(`^(#{1,6})\s`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.heading-skip",
		Title: "Nagłówki Markdown pomijają poziom (z `##` do `####` bez `###`) — WCAG 2.2.",
		Standard: "WCAG 2.2 kryterium 1.3.1 Info and Relationships; Semantic HTML " +
			"(https://developer.mozilla.org/en-US/docs/Web/HTML/Element/Heading_Elements): " +
			"nagłówki w dokumencie uporządkowane bez pominięcia poziomu.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	previous := 0
	inFence := false
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		m := atxHeader.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		level := len(m[1])
		if previous > 0 && level > previous+1 {
			results = append(results, module.Result{
				Message: "Nagłówek w wierszu " + strconv.Itoa(i+1) + " przeskakuje z poziomu " + strconv.Itoa(previous) + " do " + strconv.Itoa(level) + " — WCAG 2.2 1.3.1.",
				Fix:     "Uporządkuj nagłówki: po poziomie " + strconv.Itoa(previous) + " użyj co najwyżej " + strconv.Itoa(previous+1) + ".",
				Line:    i + 1,
			})
		}
		previous = level
	}
	return results
}

func init() { registry.Register(rule{}) }
