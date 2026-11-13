// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitbodyblankline implements vcs.commit-body-blank-line.
package commitbodyblankline

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	vcs "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-body-blank-line",
		Title:       "Komunikat commita z ciałem oddziela pierwszą linię od ciała linią pustą.",
		Standard:    "Standard komunikatów commitów (Chris Beams: „The seven rules of a great Git commit message”): druga linia jest pusta.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := vcs.ExtractMessage(ctx.Event.Object.Command)
	lines := strings.Split(message, "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[1]) == "" {
		return nil
	}
	return []module.Result{{
		Message: "Druga linia komunikatu commita nie jest pusta, chociaż istnieje ciało komunikatu.",
		Fix:     "Wstaw pustą linię po pierwszej linii i przed ciałem komunikatu commita.",
	}}
}

func init() { registry.Register(rule{}) }
