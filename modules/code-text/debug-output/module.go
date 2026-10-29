// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package debugoutput implements code-text.debug-output.
package debugoutput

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

type debugPattern struct {
	kind    string
	match   *regexp.Regexp
	allowed []classify.FileType
}

var patterns = []debugPattern{
	{"fmt.Println", regexp.MustCompile(`\bfmt\.Print(ln|f)?\s*\(`), []classify.FileType{classify.Go}},
	{"log.Println", regexp.MustCompile(`\blog\.(Print|Println|Printf)\s*\(`), []classify.FileType{classify.Go}},
	{"console.log", regexp.MustCompile(`\bconsole\.(log|debug|info)\s*\(`), []classify.FileType{classify.JavaScript, classify.TypeScript}},
	{"print", regexp.MustCompile(`(?m)^\s*print\s*\(`), []classify.FileType{classify.Python}},
	{"pp", regexp.MustCompile(`(?m)^\s*pp\s*\(`), []classify.FileType{classify.Ruby}},
	{"var_dump", regexp.MustCompile(`\bvar_dump\s*\(`), []classify.FileType{classify.PHP}},
	{"dbg", regexp.MustCompile(`\bdbg!\s*\(`), []classify.FileType{classify.Rust}},
	{"debugger", regexp.MustCompile(`(?m)^\s*debugger\s*;?\s*$`), []classify.FileType{classify.JavaScript, classify.TypeScript}},
}

const maxFindingsCount = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.debug-output",
		Title:       "Kod produkcyjny nie zawiera śladów diagnostycznych (print, console.log, fmt.Println, debugger).",
		Standard:    "Skill engineering-discipline (reguły kodu produkcyjnego Danaco): zakaz zakomentowanego kodu i logów diagnostycznych.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	var results []module.Result
	for _, p := range patterns {
		if !matchesFileType(ctx.Info.FileType, p.allowed) {
			continue
		}
		current := p.match.FindAllStringIndex(text, -1)
		if len(current) == 0 {
			continue
		}
		previousCount := len(p.match.FindAllString(previous, -1))
		if len(current) <= previousCount {
			continue
		}
		for i := previousCount; i < len(current); i++ {
			results = append(results, module.Result{
				Message: fmt.Sprintf("Kod produkcyjny zawiera ślad diagnostyczny %s w wierszu %d.", p.kind, textutil.LineOf(text, current[i][0])),
				Fix:     "Usuń ślad diagnostyczny; informację do dziennika zapisuj przez bibliotekę dziennika projektu.",
				Line:    textutil.LineOf(text, current[i][0]),
			})
			if len(results) == maxFindingsCount {
				return results
			}
		}
	}
	return results
}

func matchesFileType(got classify.FileType, allowed []classify.FileType) bool {
	for _, t := range allowed {
		if got == t {
			return true
		}
	}
	return strings.EqualFold(string(got), string(classify.Any))
}

func init() { registry.Register(rule{}) }
