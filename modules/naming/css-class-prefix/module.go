// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cssclassprefix implements naming.css-class-prefix.
package cssclassprefix

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	cssComment     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssString      = regexp.MustCompile(`"[^"\n]*"|'[^'\n]*'`)
	cssURL         = regexp.MustCompile(`(?i)url\s*\([^)]*\)`)
	classReference = regexp.MustCompile(`\.([A-Za-z_][A-Za-z0-9_-]*)`)
)

var allowedPrefixes = map[string]bool{
	"danaco": true,
	"app":    true, "page": true, "shell": true, "panel": true, "view": true,
	"nav": true, "tab": true, "menu": true, "toolbar": true,
	"card": true, "widget": true, "list": true, "grid": true, "row": true, "col": true,
	"form": true, "field": true, "input": true, "btn": true, "icon": true,
	"status": true, "state": true, "badge": true, "dialog": true, "popover": true,
	"is": true, "has": true, "u": true, "l": true,
}

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.css-class-prefix",
		Title:       "Klasa CSS zaczyna się od przedrostka komponentu interfejsu Danaco (panel-, btn-, form-…).",
		Standard:    "Standard interfejsu Danaco: każdy panel ma własny przedrostek klas; style nie mieszają się między komponentami.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.CSS},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	scanned := redactNoise(text)
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range classReference.FindAllStringSubmatchIndex(scanned, -1) {
		class := scanned[match[2]:match[3]]
		if seen[class] || isAllowed(class) {
			continue
		}
		seen[class] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Klasa CSS `.%s` nie ma przedrostka komponentu Danaco (w wierszu %d).", class, textutil.LineOf(scanned, match[0])),
			Fix:     "Nadaj klasie przedrostek komponentu, np. `panel-…`, `btn-…`, `form-…`, `card-…`, `danaco-…`; każdy panel ma własną grupę klas.",
			Line:    textutil.LineOf(scanned, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

// redactNoise zastępuje komentarze, stringi i wartości url() znakami spacji,
// zachowując długość tekstu, by numery wierszy pozostały zgodne.
func redactNoise(text string) string {
	replaceSpan := func(s string, span [2]int) string {
		return s[:span[0]] + strings.Repeat(" ", span[1]-span[0]) + s[span[1]:]
	}
	for _, loc := range cssComment.FindAllStringIndex(text, -1) {
		text = replaceSpan(text, [2]int{loc[0], loc[1]})
	}
	for _, loc := range cssString.FindAllStringIndex(text, -1) {
		text = replaceSpan(text, [2]int{loc[0], loc[1]})
	}
	for _, loc := range cssURL.FindAllStringIndex(text, -1) {
		text = replaceSpan(text, [2]int{loc[0], loc[1]})
	}
	return text
}

func isAllowed(class string) bool {
	key := strings.ToLower(class)
	if allowedPrefixes[key] {
		return true
	}
	if i := strings.IndexByte(class, '-'); i > 0 {
		return allowedPrefixes[strings.ToLower(class[:i])]
	}
	return false
}

func init() { registry.Register(rule{}) }
