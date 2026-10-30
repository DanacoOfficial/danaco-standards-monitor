// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe200sensitiveexposure implements security.cwe-200-sensitive-exposure.
package cwe200sensitiveexposure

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
	// Logowanie wartości sekretu: log.Print("… password …", pass)
	regexp.MustCompile(`(?i)(?:log|logger|fmt|print|console)\.(?:Print[a-z]*|log|info|warn|error|debug)[^(]*\(\s*[^)]*(?:password|haslo|secret|api[_-]?key|token|private[_-]?key)[^)]*,`),
	// Logowanie przez format string: fmt.Printf("password=%s"
	regexp.MustCompile(`(?i)(?:log|fmt)\.(?:Printf|Sprintf|Fprintf)\s*\([^,)]*(?:password|haslo|secret|api[_-]?key|token|private[_-]?key)[^,)]*=`),
	// Python: logging z wartością sekretu
	regexp.MustCompile(`(?i)log(?:ger)?\.(?:info|warn|warning|error|debug|critical)\s*\(\s*[^)]*(?:password|haslo|secret|api_key|token)[^)]*,`),
	// Stack trace exposed in response: HTTP 500 z pełnym traceback
	regexp.MustCompile(`(?i)(?:response|res|ctx)\.(?:send|json|write|status\s*\(\s*500\s*\))[^(]*\(\s*(?:err\.stack|traceback\.format_exc|e\.|exc_info)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-200-sensitive-exposure",
		Title: "Kod loguje albo zwraca sekret lub stos błędu z informacjami wewnętrznymi — CWE-200.",
		Standard: "CWE-200: Exposure of Sensitive Information to an Unauthorized Actor " +
			"(https://cwe.mitre.org/data/definitions/200.html); OWASP Top 10 2021 A05:2021-Security Misconfiguration; " +
			"OWASP ASVS 4.0.3 V7.4 Error Handling.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript,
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
				Message: "Kod loguje albo zwraca sekret/stack trace — podatność CWE-200 (Exposure of Sensitive Information).",
				Fix:     "Nie loguj wartości sekretów ani stacktrace'u do odpowiedzi klienta. Przy błędzie zwróć kod HTTP i ogólny komunikat; pełny stacktrace idzie wyłącznie do systemowego dziennika z redaktorem sekretów.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
