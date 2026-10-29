// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package environmentvariableprefix implements naming.environment-variable-prefix.
package environmentvariableprefix

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var reader = map[classify.FileType]*regexp.Regexp{
	classify.Go:         regexp.MustCompile(`os\.Getenv\s*\(\s*"([A-Z][A-Z0-9_]*)"\s*\)`),
	classify.Python:     regexp.MustCompile(`os\.environ(?:\.get|\[)\s*(?:\(\s*)?["']([A-Z][A-Z0-9_]*)["']`),
	classify.Shell:      regexp.MustCompile(`\$\{([A-Z][A-Z0-9_]*)[:}]`),
	classify.JavaScript: regexp.MustCompile(`process\.env\.([A-Z][A-Z0-9_]*)`),
	classify.TypeScript: regexp.MustCompile(`process\.env\.([A-Z][A-Z0-9_]*)`),
}

var allowedPrefixes = []string{"DANACO_", "DCC_"}

const maxFindings = 5

// knownAllowed lists variable names that are not Danaco-owned but are allowed in Danaco code (shell builtins etc.).
var knownAllowed = map[string]bool{
	"PATH": true, "HOME": true, "USER": true, "LANG": true, "LC_ALL": true, "LOGNAME": true, "SHELL": true,
	"TMPDIR": true, "TMP": true, "TEMP": true, "PWD": true, "OLDPWD": true, "HOSTNAME": true, "TERM": true,
	"NO_PROXY": true, "HTTP_PROXY": true, "HTTPS_PROXY": true, "FTP_PROXY": true, "ALL_PROXY": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.environment-variable-prefix",
		Title:       "Zmienna środowiska odczytywana w kodzie Danaco ma prefiks DANACO_ albo DCC_.",
		Standard:    "Standard zmiennych Danaco: zmienne własne mają prefiks DANACO_ albo DCC_; zmienne silnika Code CLI dostarcza brama; zmienne systemowe (PATH, HOME, LANG, …) są dopuszczone.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	pattern, ok := reader[ctx.Info.FileType]
	if !ok {
		return nil
	}
	text, _ := ctx.Content()
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range pattern.FindAllStringSubmatchIndex(text, -1) {
		name := text[match[2]:match[3]]
		if seen[name] || hasPrefix(name) || knownAllowed[name] || strings.Contains(previous, name) {
			continue
		}
		seen[name] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Kod odczytuje zmienną %s bez prefiksu DANACO_ ani DCC_ w wierszu %d.", name, textutil.LineOf(text, match[0])),
			Fix:     "Nadaj zmiennej nazwę z prefiksem DANACO_ albo DCC_ opisującym funkcję; zmienne silnika Code CLI dostarcza brama.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func hasPrefix(name string) bool {
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
