// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package codefencelanguage implements docs.code-fence-language.
package codefencelanguage

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var fence = regexp.MustCompile("^(?:[ ]{0,3})(`{3,}|~{3,})(.*)$")

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.code-fence-language",
		Title:       "Blok kodu w Markdown ma podany język (np. ```go, ```bash).",
		Standard:    "Konwencja Danaco dla dokumentacji: ogrodzony blok kodu niesie identyfikator języka; włącza podświetlenie i pozwala wyodrębnić fragmenty narzędziami.",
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
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var results []module.Result
	inside := false
	fenceMarker := ""
	for i, line := range lines {
		match := fence.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		marker := match[1]
		info := strings.TrimSpace(match[2])
		if inside {
			if strings.HasPrefix(marker, string(fenceMarker[0])) && len(marker) >= len(fenceMarker) && info == "" {
				inside = false
				fenceMarker = ""
			}
			continue
		}
		inside = true
		fenceMarker = marker
		if info == "" {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Blok kodu w wierszu %d nie ma podanego języka (``` bez identyfikatora).", i+1),
				Fix:     "Podaj język po otwierającym ogrodzeniu bloku, np. ```go, ```bash, ```json; dla czystego tekstu zapisz ```text.",
				Line:    i + 1,
			})
			if len(results) == maxFindings {
				break
			}
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
