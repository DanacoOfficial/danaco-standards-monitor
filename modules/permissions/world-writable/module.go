// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package worldwritable implements permissions.world-writable.
package worldwritable

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	chmodCall       = regexp.MustCompile(`\bchmod(?:\s+-\S+)*\s+(\S+)\s+([^;&|<>]+)`)
	numericMode     = regexp.MustCompile(`^0?([0-7]{3,4})$`)
	symbolicOtherW  = regexp.MustCompile(`[oa]\+w|=\S*w`)
	tmpDirPrefix    = regexp.MustCompile(`^/(?:tmp|var/tmp)(?:/|$)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "permissions.world-writable",
		Title: "chmod nadaje prawa zapisu dla innych na pliku poza /tmp albo /var/tmp.",
		Standard: "CIS Linux Benchmark 1.0.0+ sekcja 6.1.9 Ensure no world writable files exist; " +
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
		if !grantsWorldWrite(mode) {
			continue
		}
		for _, p := range parsePaths(m[2]) {
			if tmpDirPrefix.MatchString(p) {
				continue
			}
			results = append(results, module.Result{
				Message: "chmod daje world-write na " + p + " (tryb " + mode + ") — CIS Linux Benchmark 6.1.9.",
				Fix:     "Nie nadawaj world-write; właściciel ma `w`, grupa ma `w` tylko jeśli konieczne. World-writable dozwolone jedynie w /tmp i /var/tmp ze sticky bitem.",
			})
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

func grantsWorldWrite(mode string) bool {
	if m := numericMode.FindStringSubmatch(mode); m != nil {
		digits := m[1]
		last := digits[len(digits)-1]
		return last == '2' || last == '3' || last == '6' || last == '7'
	}
	return symbolicOtherW.MatchString(mode)
}

func init() { registry.Register(rule{}) }
