// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package relativepathinreply implements agent-control.relative-path-in-reply.
package relativepathinreply

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	pathLike   = regexp.MustCompile(`^(\./|\.\./)?[A-Za-z0-9._@-]+(/[A-Za-z0-9._@-]+)*(/|\.[A-Za-z0-9]{1,8})$`)
	fence      = regexp.MustCompile("(?s)```.*?```")
)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "agent-control.relative-path-in-reply",
		Title:       "Odpowiedź podaje ścieżki plików wyłącznie w pełnej postaci bezwzględnej.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: katalog roboczy sesji jest inny niż katalog sesji, ścieżka względna nie otwiera się w podglądzie aplikacji.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.MessageReply}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	text = fence.ReplaceAllStringFunc(text, func(block string) string {
		return strings.Repeat("\n", strings.Count(block, "\n"))
	})
	var results []module.Result
	for _, match := range inlineCode.FindAllStringSubmatchIndex(text, -1) {
		candidate := text[match[2]:match[3]]
		if !relativePath(candidate) {
			continue
		}
		results = append(results, module.Result{
			Message: fmt.Sprintf("Odpowiedź podaje ścieżkę względną `%s`; w podglądzie aplikacji taka ścieżka się nie otwiera.", candidate),
			Fix:     "Podaj pełną ścieżkę bezwzględną zaczynającą się od /.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func relativePath(s string) bool {
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~") || strings.HasPrefix(s, "$") || strings.Contains(s, "://") {
		return false
	}
	return strings.Contains(s, "/") && pathLike.MatchString(s)
}

func init() { registry.Register(rule{}) }
