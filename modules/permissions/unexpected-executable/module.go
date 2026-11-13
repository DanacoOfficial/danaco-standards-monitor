// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unexpectedexecutable implements permissions.unexpected-executable.
package unexpectedexecutable

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	chmodCall    = regexp.MustCompile(`\bchmod(?:\s+-\S+)*\s+(\S+)\s+([^;&|<>]+)`)
	numericMode  = regexp.MustCompile(`^0?([0-7]{3,4})$`)
	symbolicSUID = regexp.MustCompile(`([ug]\+s|^\+s|=.*s)`)
	symbolicExec = regexp.MustCompile(`[ugoa]*\+x|=\S*x`)
	dataDirs     = regexp.MustCompile(`/(data|docs|documents|assets|content|logs|environments/[^/]+/data)/`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "permissions.unexpected-executable",
		Title: "chmod ustawia bit setuid/setgid albo +x plikom w katalogu danych/dokumentów.",
		Standard: "CIS Linux Benchmark 1.0.0+ sekcja 6.1 System File Permissions (6.1.12 SUID, 6.1.13 SGID); " +
			"OWASP ASVS 4.0.3 V12.4 Access Permissions.",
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
	for _, m := range chmodCall.FindAllStringSubmatch(cmd, -1) {
		mode := m[1]
		paths := parsePaths(m[2])
		if hasSetUIDSetGID(mode) {
			for _, p := range paths {
				results = append(results, module.Result{
					Message: "chmod ustawia bit setuid/setgid na " + p + " (tryb " + mode + ") — CIS Linux Benchmark 6.1.12/13.",
					Fix:     "Nie nadawaj setuid/setgid; użyj capabilities (`setcap`) albo polityki sudoers z ograniczeniem na konkretne polecenie.",
				})
			}
			continue
		}
		if !hasExec(mode) {
			continue
		}
		for _, p := range paths {
			if dataDirs.MatchString(p) {
				results = append(results, module.Result{
					Message: "chmod +x na pliku w katalogu danych/dokumentów: " + p + " — pliki danych nie są wykonywalne.",
					Fix:     "Jeśli plik ma być skryptem, przenieś do `bin/` albo `scripts/`; jeśli nie, usuń bit wykonywalny (`chmod -x`).",
				})
			}
		}
	}
	return results
}

func parsePaths(raw string) []string {
	var out []string
	for _, token := range strings.Fields(raw) {
		if strings.HasPrefix(token, "-") {
			continue
		}
		out = append(out, token)
	}
	return out
}

func hasSetUIDSetGID(mode string) bool {
	if m := numericMode.FindStringSubmatch(mode); m != nil {
		digits := m[1]
		if len(digits) == 4 && (digits[0] == '4' || digits[0] == '6' || digits[0] == '2' || digits[0] == '7') {
			return true
		}
	}
	return symbolicSUID.MatchString(mode)
}

func hasExec(mode string) bool {
	if m := numericMode.FindStringSubmatch(mode); m != nil {
		digits := m[1]
		for _, c := range digits {
			if c == '1' || c == '3' || c == '5' || c == '7' {
				return true
			}
		}
		return false
	}
	return symbolicExec.MatchString(mode)
}

func init() { registry.Register(rule{}) }
