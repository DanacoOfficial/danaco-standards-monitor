// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitsignoff implements vcs.commit-signoff.
package commitsignoff

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	commitmessage "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

var signoff = regexp.MustCompile(`(?m)^Signed-off-by:\s*.+<.+@.+>\s*$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-signoff",
		Title:       "Komunikat commita zawiera linię Signed-off-by (DCO 1.1).",
		Standard:    "Developer Certificate of Origin 1.1: commit wprowadzający kod zawiera linię Signed-off-by zatwierdzającą pochodzenie.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	command := ctx.Event.Object.Command
	if commandHasSignoffFlag(command) {
		return nil
	}
	message := commitmessage.ExtractMessage(command)
	if message != "" && signoff.MatchString(message) {
		return nil
	}
	return []module.Result{{
		Message: "Komunikat commita nie zawiera linii Signed-off-by.",
		Fix:     "Dopisz linię Signed-off-by: Imię Nazwisko <adres@danaco-group.pl> albo uruchom `git commit --signoff` (`-s`).",
	}}
}

func commandHasSignoffFlag(command string) bool {
	for _, token := range strings.Fields(command) {
		if token == "--signoff" || token == "-s" {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
