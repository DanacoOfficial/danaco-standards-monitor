// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe89sqlinjection implements security.cwe-89-sql-injection.
package cwe89sqlinjection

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
	// Go: db.Query / db.Exec / sqlx.Select z konkatenacją lub Sprintf
	regexp.MustCompile(`(?i)\b(?:db|conn|tx|sqlx)\.(?:Query|QueryRow|Exec|Select|Get|Prepare)(?:Context)?\([^)]*(\+\s*\w|fmt\.Sprintf|strings\.Join)`),
	// Python: cursor.execute / connection.execute z f-string, %, +
	regexp.MustCompile(`\.execute\s*\(\s*(?:f["']|["'][^"']*["']\s*%|["'][^"']*["']\s*\+)`),
	// Python: cursor.execute(f"SELECT ... {var}")
	regexp.MustCompile(`\.execute\s*\(\s*f["'][^"']*\{`),
	// JavaScript / TypeScript: template literal w query / knex.raw
	regexp.MustCompile("(?:query|execute|raw)\\s*\\(\\s*`[^`]*\\$\\{"),
	// JavaScript / TypeScript: knex / sequelize z konkatenacją
	regexp.MustCompile(`\.(?:query|raw|execute)\s*\(\s*["'][^"']*["']\s*\+`),
	// PHP: mysqli_query / PDO::query z konkatenacją
	regexp.MustCompile(`\b(?:mysqli_query|->query|->exec)\s*\(\s*(?:[^,)]*,\s*)?["'][^"']*["']\s*\.`),
	regexp.MustCompile(`\b(?:mysqli_query|->query|->exec)\s*\([^)]*\$_(?:GET|POST|REQUEST)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-89-sql-injection",
		Title: "Kod buduje zapytanie SQL konkatenacją albo interpolacją — CWE-89.",
		Standard: "CWE-89: Improper Neutralization of Special Elements used in an SQL Command " +
			"(https://cwe.mitre.org/data/definitions/89.html); OWASP Top 10 2021 A03:2021-Injection; " +
			"OWASP ASVS 4.0.3 V5.3.4 Parameterized queries.",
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
	for _, p := range patterns {
		if loc := p.FindStringIndex(text); loc != nil {
			return []module.Result{{
				Message: "Kod buduje zapytanie SQL konkatenacją ciągu znaków albo interpolacją — podatność CWE-89 (SQL Injection).",
				Fix:     "Użyj parametryzowanych zapytań: `db.Query(\"SELECT ... WHERE id = ?\", id)` (Go), `cursor.execute(\"... %s\", (var,))` (Python), `?` placeholder (JavaScript knex, PHP PDO).",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
