// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package orphanprocess implements runtime.orphan-process.
package orphanprocess

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	backgroundAmp    = regexp.MustCompile(`(?m)[^&]&\s*(?:$|[^&])`)
	nohupInvocation  = regexp.MustCompile(`\bnohup\s+[^\n]+`)
	redirectPresent  = regexp.MustCompile(`(?:>\s*\S|&>\s*\S|2>&1|>>\s*\S)`)
	waitPresent      = regexp.MustCompile(`\bwait\b|\bdisown\b`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "runtime.orphan-process",
		Title: "Shell command uruchamia program w tle bez disown lub nohup z przekierowaniem.",
		Standard: "POSIX.1-2024 wait(2), waitpid(2), nohup(1); systemd.service(5) sekcje Type= i Restart= " +
			"dla usług długotrwałych.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.ShellCommand}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	cmd := ctx.Event.Object.Command
	if cmd == "" {
		return nil
	}
	var results []module.Result
	for _, call := range nohupInvocation.FindAllString(cmd, -1) {
		if !strings.Contains(call, "&") {
			continue
		}
		if !redirectPresent.MatchString(call) {
			results = append(results, module.Result{
				Message: "nohup bez przekierowania wyjścia pozostawi `nohup.out` w cwd: " + strings.TrimSpace(call),
				Fix:     "Dopisz `>/var/log/<nazwa>.log 2>&1` albo `>/dev/null 2>&1` do `nohup <cmd> …`.",
			})
		}
	}
	bgParts := backgroundAmp.FindAllString(cmd, -1)
	if len(bgParts) == 0 {
		return results
	}
	if waitPresent.MatchString(cmd) {
		return results
	}
	if strings.Contains(cmd, "nohup ") {
		return results
	}
	results = append(results, module.Result{
		Message: "Proces w tle uruchomiony bez `wait` ani `disown`; po zakończeniu powłoki stanie się osierocony (POSIX wait(2)).",
		Fix:     "Dopisz `wait` albo `disown` po `&`; dla usług długotrwałych użyj jednostki systemd (`systemd-run --user`).",
	})
	return results
}

func init() { registry.Register(rule{}) }
