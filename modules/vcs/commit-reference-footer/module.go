// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitreferencefooter implements vcs.commit-reference-footer.
package commitreferencefooter

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	vcs "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

var (
	typeHeader = regexp.MustCompile(`^(feat|fix)(\([a-z0-9-]+\))?!?: `)
	footer     = regexp.MustCompile(`(?m)^(Refs|Closes|Fixes|Related):\s*\S+`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-reference-footer",
		Title:       "Commit typu feat/fix ma w komunikacie footer z odwołaniem do zadania (Refs/Closes/Fixes/Related).",
		Standard:    "Standard commitów Danaco: zmiany funkcjonalne i poprawki błędów wskazują zadanie w rejestrze zadań (albo decyzję Danaco Official) w footerze Refs/Closes/Fixes/Related.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := vcs.ExtractMessage(ctx.Event.Object.Command)
	if message == "" {
		return nil
	}
	subject := strings.SplitN(message, "\n", 2)[0]
	if !typeHeader.MatchString(subject) {
		return nil
	}
	if footer.MatchString(message) {
		return nil
	}
	return []module.Result{{
		Message: "Commit typu feat/fix nie zawiera footera z odwołaniem do zadania.",
		Fix:     "Dopisz w ostatnich wierszach komunikatu: Refs: <identyfikator> albo Closes: <identyfikator> z odwołaniem do zadania w rejestrze zadań.",
	}}
}

func init() { registry.Register(rule{}) }
