// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package goerrorignored implements code-text.go-error-ignored.
package goerrorignored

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
	// _, _ = <func>
	regexp.MustCompile(`_\s*,\s*_\s*=\s*\w+(?:\.\w+)*\s*\(`),
	// Pominięty błąd przy wywołaniu zwracającym (val, err): f, _ := os.Open(...)
	regexp.MustCompile(`,\s*_\s*(?::=|=)\s*\w+(?:\.\w+)*\s*\(`),
	// errcheck antipattern: defer file.Close() bez obsługi błędu zwracanego
	regexp.MustCompile(`(?m)^\s*defer\s+\w+\.Close\(\)\s*$`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "code-text.go-error-ignored",
		Title: "Kod Go ignoruje zwrócony błąd — Go Code Review Comments.",
		Standard: "Go Code Review Comments (https://go.dev/wiki/CodeReviewComments) sekcja Indent Error Flow " +
			"i Don't Panic; Effective Go (https://go.dev/doc/effective_go#errors).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Go},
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
				Message: "Kod Go ignoruje zwrócony błąd (`_ =`, `defer Close()`) — Go Code Review Comments.",
				Fix:     "Obsłuż błąd: `if err := fn(); err != nil { return err }`. Dla `defer file.Close()` użyj `defer func() { if cerr := file.Close(); cerr != nil { … } }()`.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
