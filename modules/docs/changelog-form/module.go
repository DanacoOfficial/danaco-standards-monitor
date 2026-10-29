// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package changelogform implements docs.changelog-form.
package changelogform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var header = regexp.MustCompile(`^##\s*\[(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?|Unreleased|Niezwolnione)\](\s*[-–]\s*(\d{4}-\d{2}-\d{2}))?\s*$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.changelog-form",
		Title:       "Plik CHANGELOG.md ma pozycje w formacie Keep a Changelog.",
		Standard:    "Keep a Changelog 1.1.0; standard dziennika zmian Danaco (pozycja: `## [MAJOR.MINOR.PATCH] - RRRR-MM-DD`).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Base != "CHANGELOG.md" {
		return nil
	}
	text, _ := ctx.Content()
	var bad []int
	sawAny := false
	for index, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "## ") {
			continue
		}
		sawAny = true
		if !header.MatchString(line) {
			bad = append(bad, index+1)
		}
	}
	if len(bad) == 0 && sawAny {
		return nil
	}
	if !sawAny {
		return []module.Result{{
			Message: "Plik CHANGELOG.md nie zawiera pozycji dziennika zmian (brak nagłówków drugiego poziomu).",
			Fix:     "Dopisz pozycję w formacie `## [MAJOR.MINOR.PATCH] - RRRR-MM-DD` z sekcjami Added, Changed, Fixed, Removed.",
			Line:    1,
		}}
	}
	return []module.Result{{
		Message: "Plik CHANGELOG.md zawiera pozycje w nieznanym formacie (najpierw w wierszu " + decimal(bad[0]) + ").",
		Fix:     "Nadaj pozycjom nagłówek `## [MAJOR.MINOR.PATCH] - RRRR-MM-DD` albo `## [Unreleased]`.",
		Line:    bad[0],
	}}
}

func decimal(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func init() { registry.Register(rule{}) }
