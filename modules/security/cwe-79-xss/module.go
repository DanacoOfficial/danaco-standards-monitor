// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe79xss implements security.cwe-79-xss.
package cwe79xss

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var patterns = []*regexp.Regexp{
	// JavaScript / TypeScript: innerHTML / outerHTML / document.write z konkatenacją lub template literal
	regexp.MustCompile(`\.(?:innerHTML|outerHTML|insertAdjacentHTML|writeln?)\s*(?:=|\()\s*(?:["'][^"']*["']\s*\+|` + "`" + `[^` + "`" + `]*\$\{|[A-Za-z_$][A-Za-z0-9_$]*\s*\+)`),
	// React: dangerouslySetInnerHTML — zawsze warning (sprawdź odkażanie DOMPurify/sanitizeHtml).
	regexp.MustCompile(`dangerouslySetInnerHTML\s*[:=]\s*\{\s*__html\s*:`),
	// Go template/html: template.HTML(...) z konkatenacją
	regexp.MustCompile(`template\.HTML\(\s*[^)]*\+`),
	// Python Jinja2: |safe filter on user input
	regexp.MustCompile(`\{\{\s*[A-Za-z_][A-Za-z0-9_]*\s*\|\s*safe\s*\}\}`),
	// PHP: echo bezpośrednio $_GET/$_POST/$_REQUEST bez htmlspecialchars
	regexp.MustCompile(`\becho\s+\$_(?:GET|POST|REQUEST)`),
	// PHP: print bezpośrednio
	regexp.MustCompile(`\bprint\s+\$_(?:GET|POST|REQUEST)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-79-xss",
		Title: "Kod wstrzykuje treść do HTML bez odkażania — CWE-79.",
		Standard: "CWE-79: Improper Neutralization of Input During Web Page Generation " +
			"(https://cwe.mitre.org/data/definitions/79.html); OWASP Top 10 2021 A03:2021-Injection; " +
			"OWASP ASVS 4.0.3 V5.3.3 Output encoding.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.JavaScript, classify.TypeScript, classify.Go, classify.Python,
				classify.PHP, classify.HTML,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	for _, p := range patterns {
		if loc := p.FindStringIndex(text); loc != nil {
			return []module.Result{{
				Message: "Kod wstrzykuje treść do HTML bez odkażania — podatność CWE-79 (Cross-site Scripting).",
				Fix:     "Użyj kodowania wyjścia (JavaScript: textContent zamiast innerHTML, DOMPurify.sanitize; React: bez dangerouslySetInnerHTML lub z DOMPurify; Go: html/template; PHP: htmlspecialchars).",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
