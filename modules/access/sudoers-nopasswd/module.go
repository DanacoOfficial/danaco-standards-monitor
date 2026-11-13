// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sudoersnopasswd implements access.sudoers-nopasswd.
package sudoersnopasswd

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	nopasswdLine = regexp.MustCompile(`\bNOPASSWD\s*:`)
	wildcardLine = regexp.MustCompile(`=\s*(?:\([^)]+\)\s*)?ALL\s*$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "access.sudoers-nopasswd",
		Title: "Plik sudoers przyznaje NOPASSWD albo nieograniczony ALL — CIS Linux 5.3.",
		Standard: "CIS Linux Benchmark 1.0.0+ sekcja 5.3 Configure sudo " +
			"(5.3.4 Ensure sudo requires authentication); OWASP ASVS 4.0.3 V4 Access Control.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if !isSudoersFile(path) {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if nopasswdLine.MatchString(trimmed) {
			results = append(results, module.Result{
				Message: "Plik sudoers przyznaje `NOPASSWD` — CIS Linux Benchmark 5.3.4 wymaga uwierzytelnienia.",
				Fix:     "Usuń `NOPASSWD:` z wiersza. Jeśli automat wymaga uruchomienia polecenia bez hasła, wprowadź dedykowane konto usługi z ograniczoną listą dozwolonych poleceń.",
				Line:    i + 1,
			})
			continue
		}
		if wildcardLine.MatchString(trimmed) {
			results = append(results, module.Result{
				Message: "Plik sudoers przyznaje `ALL` bez ograniczenia poleceń — CIS Linux Benchmark 5.3.",
				Fix:     "Zdefiniuj listę dozwolonych poleceń (`User_Alias`, `Cmnd_Alias`); unikaj `ALL`.",
				Line:    i + 1,
			})
		}
	}
	return results
}

func isSudoersFile(path string) bool {
	if path == "/etc/sudoers" {
		return true
	}
	dir := filepath.Dir(path)
	return dir == "/etc/sudoers.d" || strings.HasSuffix(dir, "/sudoers.d")
}

func init() { registry.Register(rule{}) }
