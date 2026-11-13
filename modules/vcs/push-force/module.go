// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package pushforce implements vcs.push-force.
package pushforce

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	forcePush       = regexp.MustCompile(`\bgit\b[^\n;&|]*\bpush\b[^\n;&|]*(?:--force\b|-f\b)`)
	forceWithLease  = regexp.MustCompile(`--force-with-lease\b`)
	forceIfIncludes = regexp.MustCompile(`--force-if-includes\b`)
	noForceCombined = `--force-with-lease i --force-if-includes`
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.push-force",
		Title:       "Wypchnięcie zmian z opcją --force używa jednoczesnego zabezpieczenia --force-with-lease.",
		Standard:    "Standard git w Danaco: wypchnięcie --force bez --force-with-lease nadpisuje gałąź bez sprawdzenia; zabronione poza pracą administracyjną.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitPush, event.ShellCommand}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	command := ctx.Event.Object.Command
	if command == "" || !forcePush.MatchString(command) {
		return nil
	}
	if forceWithLease.MatchString(command) {
		return nil
	}
	return []module.Result{{
		Message: "Polecenie wypchnięcia używa --force bez " + noForceCombined + ".",
		Fix:     "Zamień --force (albo -f) na --force-with-lease (opcjonalnie z --force-if-includes); nadpisanie gałęzi bez sprawdzenia jest zabronione.",
	}}
}

func init() { registry.Register(rule{}) }
