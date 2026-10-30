// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package htmllangattr implements docs.html-lang-attr.
package htmllangattr

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	htmlTag     = regexp.MustCompile(`(?is)<html(\s[^>]*)?>`)
	langAttr    = regexp.MustCompile(`(?i)\blang\s*=`)
	imgTag      = regexp.MustCompile(`(?is)<img(\s[^>]*)?/?>`)
	altAttr     = regexp.MustCompile(`(?i)\balt\s*=`)
	ariaRolePre = regexp.MustCompile(`(?i)role\s*=\s*["']?presentation`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.html-lang-attr",
		Title: "HTML ma atrybut `lang` na `<html>` i `alt` na `<img>` — WCAG 2.2.",
		Standard: "WCAG 2.2 kryterium 3.1.1 Language of Page; kryterium 1.1.1 Non-text Content; " +
			"HTML Living Standard (https://html.spec.whatwg.org/) sekcje html.lang i img.alt.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.HTML},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	if m := htmlTag.FindStringIndex(text); m != nil {
		tag := text[m[0]:m[1]]
		if !langAttr.MatchString(tag) {
			results = append(results, module.Result{
				Message: "Element `<html>` nie ma atrybutu `lang` — WCAG 2.2 kryterium 3.1.1.",
				Fix:     "Dodaj `lang` do znacznika: `<html lang=\"pl\">`.",
				Line:    textutil.LineOf(text, m[0]),
			})
		}
	}
	for _, m := range imgTag.FindAllStringIndex(text, -1) {
		tag := text[m[0]:m[1]]
		if ariaRolePre.MatchString(tag) {
			continue
		}
		if !altAttr.MatchString(tag) {
			results = append(results, module.Result{
				Message: "Element `<img>` nie ma atrybutu `alt` — WCAG 2.2 kryterium 1.1.1.",
				Fix:     "Dodaj `alt` do znacznika: `<img src=\"...\" alt=\"opis\">`. Dla obrazów dekoracyjnych: `alt=\"\"` albo `role=\"presentation\"`.",
				Line:    textutil.LineOf(text, m[0]),
			})
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
