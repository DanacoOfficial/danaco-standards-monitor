// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe22pathtraversal implements security.cwe-22-path-traversal.
package cwe22pathtraversal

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
	// Go: filepath.Join / os.Open / os.ReadFile z konkatenacją po użytkownikowym wejściu
	regexp.MustCompile(`(?:os\.Open(?:File)?|os\.ReadFile|ioutil\.ReadFile|filepath\.Join)\([^)]*\+\s*\w+(?:\.(?:URL|Query|Form|Body|Params)|\(req\))`),
	// Go: ścieżka z `..` wpisana w kod
	regexp.MustCompile(`(?:os\.Open(?:File)?|os\.ReadFile|ioutil\.ReadFile)\(\s*["'][^"']*\.\.[/\\][^"']*["']`),
	// Python: open() z konkatenacją request.args / sys.argv
	regexp.MustCompile(`open\s*\(\s*(?:["'][^"']*["']\s*\+\s*)?(?:request\.(?:args|form|values)|sys\.argv)`),
	regexp.MustCompile(`open\s*\(\s*f["'][^"']*\{(?:request\.|input|sys\.argv)`),
	// JavaScript / TypeScript: fs.readFileSync z konkatenacją req.query / req.params / req.body
	regexp.MustCompile(`fs\.(?:readFile|readFileSync|writeFile|writeFileSync|createReadStream)\s*\(\s*[^,)]*(?:\+\s*req\.|` + "`" + `[^` + "`" + `]*\$\{req\.)`),
	// PHP: file_get_contents / include / require z $_GET / $_POST
	regexp.MustCompile(`\b(?:file_get_contents|readfile|include|require|include_once|require_once)\s*\(\s*(?:["'][^"']*["']\s*\.\s*)?\$_(?:GET|POST|REQUEST)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-22-path-traversal",
		Title: "Kod otwiera plik ze ścieżką z zewnętrznego wejścia bez normalizacji — CWE-22.",
		Standard: "CWE-22: Improper Limitation of a Pathname to a Restricted Directory " +
			"(https://cwe.mitre.org/data/definitions/22.html); OWASP Top 10 2021 A01:2021-Broken Access Control; " +
			"OWASP ASVS 4.0.3 V12.3.4 Validate file paths.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	for _, p := range patterns {
		if loc := p.FindStringIndex(text); loc != nil {
			return []module.Result{{
				Message: "Kod otwiera plik ze ścieżką z zewnętrznego wejścia bez normalizacji — podatność CWE-22 (Path Traversal).",
				Fix:     "Normalizuj ścieżkę (`filepath.Clean`, `os.path.normpath`), zablokuj `..` i sprawdź, czy wynik mieści się w dozwolonym katalogu (`strings.HasPrefix(abs, root)`).",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
