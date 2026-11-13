// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitattribution implements vcs.commit-attribution.
package commitattribution

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	vcs "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

const attributionLine = "Co-Authored-By: Danaco Code CLI <support@danaco-group.pl>"

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-attribution",
		Title:       "Commit tworzony przez agenta zawiera linię atrybucji Danaco Code CLI.",
		Standard:    "Wymóg atrybucji commitów tworzonych w Danaco Code CLI (atrybucja agenta: Co-Authored-By: Danaco Code CLI <support@danaco-group.pl>).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	role := ctx.Event.Actor.Role
	if role != event.RoleAgent && role != event.RoleSubagent {
		return nil
	}
	message := vcs.ExtractMessage(ctx.Event.Object.Command)
	if message == "" {
		return nil
	}
	for _, line := range strings.Split(message, "\n") {
		if strings.TrimSpace(line) == attributionLine {
			return nil
		}
	}
	return []module.Result{{
		Message: "Komunikat commita tworzonego przez agenta nie zawiera linii atrybucji Danaco Code CLI.",
		Fix:     "Dopisz jako ostatnią linię komunikatu commita: " + attributionLine + ".",
	}}
}

func init() { registry.Register(rule{}) }
