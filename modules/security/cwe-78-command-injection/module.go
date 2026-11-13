// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe78commandinjection implements security.cwe-78-command-injection.
package cwe78commandinjection

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var patterns = []*regexp.Regexp{
	// Go: exec.Command with string concatenation / Sprintf wewnątrz argumentów
	regexp.MustCompile(`exec\.Command\([^)]*(\+\s*\w|fmt\.Sprintf|strings\.Join)`),
	// Python: os.system / subprocess with shell=True
	regexp.MustCompile(`(?:os\.system|subprocess\.(?:call|run|Popen))\(\s*[^"'(,)]*(?:\+|%|f["'])`),
	regexp.MustCompile(`subprocess\.(?:call|run|Popen)\([^)]*shell\s*=\s*True`),
	// JavaScript / TypeScript: child_process exec with concat / template literal
	regexp.MustCompile(`child_process\.exec(?:Sync)?\(\s*(?:["'][^"']*\$\{|["'][^"']*["']\s*\+)`),
	regexp.MustCompile("child_process\\.exec(?:Sync)?\\(\\s*`[^`]*\\$\\{"),
	// Ruby: system / backticks with interpolation
	regexp.MustCompile(`(?:system|exec|%x)\(\s*"[^"]*#\{`),
	// PHP: shell_exec / exec / system with concat
	regexp.MustCompile(`(?:shell_exec|exec|system|passthru|popen)\s*\(\s*(?:["'][^"']*["']\s*\.|\$)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-78-command-injection",
		Title: "Kod uruchamia polecenie powłoki z konkatenacją lub podstawieniem — CWE-78.",
		Standard: "CWE-78: Improper Neutralization of Special Elements used in an OS Command " +
			"(https://cwe.mitre.org/data/definitions/78.html); OWASP Top 10 2021 A03:2021-Injection.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript,
				classify.Ruby, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	var results []module.Result
	for _, p := range patterns {
		if loc := p.FindStringIndex(text); loc != nil {
			results = append(results, module.Result{
				Message: "Kod uruchamia polecenie powłoki z konkatenacją ciągu znaków albo podstawieniem — podatność CWE-78 (OS Command Injection).",
				Fix:     "Przekazuj argumenty jako osobne pola tablicy, nie konkatenuj z napisem. W Go: `exec.Command(name, arg1, arg2)`. W Pythonie: `subprocess.run([cmd, arg1, arg2], shell=False)`.",
				Line:    textutil.LineOf(text, loc[0]),
			})
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
