// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sshpermitroot implements access.ssh-permit-root.
package sshpermitroot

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
	permitRootYes      = regexp.MustCompile(`(?i)^\s*PermitRootLogin\s+(yes|without-password)\b`)
	passwordAuthYes    = regexp.MustCompile(`(?i)^\s*PasswordAuthentication\s+yes\b`)
	emptyPasswordsYes  = regexp.MustCompile(`(?i)^\s*PermitEmptyPasswords\s+yes\b`)
	protocolOne        = regexp.MustCompile(`(?i)^\s*Protocol\s+1\b`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "access.ssh-permit-root",
		Title: "Konfiguracja SSH pozwala na logowanie root, puste hasła, hasła lub Protocol 1 — CIS Linux 5.2.",
		Standard: "CIS Linux Benchmark 1.0.0+ sekcja 5.2 Configure SSH Server " +
			"(5.2.8 Disable SSH Root Login, 5.2.9 Disable Empty Passwords, 5.2.4 Protocol 2); " +
			"OWASP ASVS 4.0.3 V2 Authentication; sshd_config(5).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !isSSHDConfig(ctx.Event.Object.Path) {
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
		switch {
		case permitRootYes.MatchString(trimmed):
			results = append(results, module.Result{
				Message: "sshd_config pozwala na `PermitRootLogin yes` — CIS Linux Benchmark 5.2.8.",
				Fix:     "Ustaw `PermitRootLogin no` albo `prohibit-password`.",
				Line:    i + 1,
			})
		case emptyPasswordsYes.MatchString(trimmed):
			results = append(results, module.Result{
				Message: "sshd_config pozwala na `PermitEmptyPasswords yes` — CIS Linux Benchmark 5.2.9.",
				Fix:     "Ustaw `PermitEmptyPasswords no`.",
				Line:    i + 1,
			})
		case passwordAuthYes.MatchString(trimmed):
			results = append(results, module.Result{
				Message: "sshd_config pozwala na `PasswordAuthentication yes` — hasła podatne na brute-force.",
				Fix:     "Wymuszaj uwierzytelnienie kluczami SSH: `PasswordAuthentication no` + `PubkeyAuthentication yes`.",
				Line:    i + 1,
			})
		case protocolOne.MatchString(trimmed):
			results = append(results, module.Result{
				Message: "sshd_config używa `Protocol 1` — CIS Linux Benchmark 5.2.4 wymaga Protocol 2.",
				Fix:     "Ustaw `Protocol 2`.",
				Line:    i + 1,
			})
		}
	}
	return results
}

func isSSHDConfig(path string) bool {
	base := filepath.Base(path)
	if base == "sshd_config" {
		return true
	}
	dir := filepath.Dir(path)
	return (dir == "/etc/ssh/sshd_config.d" || strings.HasSuffix(dir, "/sshd_config.d")) && strings.HasSuffix(base, ".conf")
}

func init() { registry.Register(rule{}) }
