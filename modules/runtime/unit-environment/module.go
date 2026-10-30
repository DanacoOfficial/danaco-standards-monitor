// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unitenvironment implements runtime.unit-environment-check.
package unitenvironment

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	envLine     = regexp.MustCompile(`(?mi)^\s*Environment\s*=\s*"?([A-Za-z_][A-Za-z0-9_]*)=([^\n"]*)"?\s*$`)
	envFileLine = regexp.MustCompile(`(?mi)^\s*EnvironmentFile\s*=\s*(-?)([^\s]+)\s*$`)
	secretKey   = regexp.MustCompile(`(?i)(PASSWORD|TOKEN|SECRET|API_KEY|PRIVATE_KEY)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "runtime.unit-environment-check",
		Title: "Jednostka systemd nie wpisuje sekretów w Environment= i ma EnvironmentFile= ścieżką bezwzględną.",
		Standard: "systemd.exec(5) sekcje Environment= i EnvironmentFile=; systemd.unit(5) Variable expansion. " +
			"Pliki sekretów w /etc/danaco/secrets/<projekt>/ (standard Danaco §6 commita 4a7706e).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	var results []module.Result
	for _, match := range envLine.FindAllStringSubmatchIndex(text, -1) {
		key := text[match[2]:match[3]]
		value := strings.TrimSpace(text[match[4]:match[5]])
		if !secretKey.MatchString(key) {
			continue
		}
		if value == "" || strings.ContainsAny(value, "$%") {
			continue
		}
		results = append(results, module.Result{
			Message: "Jednostka systemd zawiera literał sekretu w `Environment=" + key + "=…`.",
			Fix:     "Nie wpisuj wartości sekretów w Environment=; użyj `EnvironmentFile=/etc/danaco/secrets/<projekt>/env` z pliku z `0640 root:<grupa>`.",
			Line:    textutil.LineOf(text, match[0]),
		})
	}
	for _, match := range envFileLine.FindAllStringSubmatchIndex(text, -1) {
		path := text[match[4]:match[5]]
		line := textutil.LineOf(text, match[0])
		if !filepath.IsAbs(path) {
			results = append(results, module.Result{
				Message: "Jednostka systemd ma `EnvironmentFile=" + path + "` bez ścieżki bezwzględnej.",
				Fix:     "Podaj pełną ścieżkę zaczynającą się od /; systemd.exec(5) wymaga ścieżki bezwzględnej.",
				Line:    line,
			})
			continue
		}
		if isInProjectTree(path) {
			results = append(results, module.Result{
				Message: "Jednostka systemd ma `EnvironmentFile=" + path + "` w drzewie projektu.",
				Fix:     "Przenieś plik do /etc/danaco/secrets/<projekt>/ (pliki sekretów nie leżą w drzewie projektu).",
				Line:    line,
			})
		}
	}
	return results
}

func isInProjectTree(path string) bool {
	markers := []string{"/danaco-projects/", "/danaco-users/", "/srv/", "/home/"}
	for _, m := range markers {
		if strings.Contains(path, m) {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
