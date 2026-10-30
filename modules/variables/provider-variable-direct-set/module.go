// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package providervariabledirectset implements variables.provider-variable-direct-set.
package providervariabledirectset

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	assignment   = regexp.MustCompile(`(?m)(?:^|\s|;|&)(?:export\s+)?([A-Z][A-Z0-9_]*)\s*=\s*(\S+)`)
	providerName = regexp.MustCompile(`^(CLAUDE|ANTHROPIC|OPENAI|GOOGLE_API_KEY|GEMINI_API_KEY|MISTRAL_API_KEY|CO_API_KEY|HF_TOKEN)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "variables.provider-variable-direct-set",
		Title: "Zmienne dostawcy modelu AI nie są ustawiane wprost w kodzie ani powłoce.",
		Standard: "Twelve-Factor App III Config (https://12factor.net/config): konfiguracja w zmiennych środowiska, " +
			"nie w kodzie. Zmienne dostawcy ustawia warstwa systemu (pam_env, profile.d, EnvironmentFile systemd).",
		Severity:    verdict.Error,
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
	for _, m := range assignment.FindAllStringSubmatch(cmd, -1) {
		key, value := m[1], strings.Trim(m[2], `"'`)
		if !providerName.MatchString(key) {
			continue
		}
		if isReferenceValue(value) {
			continue
		}
		results = append(results, module.Result{
			Message: "Zmienna dostawcy `" + key + "` jest ustawiana wprost w poleceniu — Twelve-Factor App III.",
			Fix:     "Ustaw zmienną dostawcy przez warstwę systemu: /etc/environment, /etc/pam_env.conf, /etc/profile.d/*.sh albo EnvironmentFile= jednostki systemd. Nie wpisuj wartości w kodzie ani w `export`.",
		})
	}
	return results
}

func isReferenceValue(value string) bool {
	trimmed := strings.TrimPrefix(strings.TrimPrefix(value, `"`), "'")
	return strings.HasPrefix(trimmed, "$")
}

func init() { registry.Register(rule{}) }
