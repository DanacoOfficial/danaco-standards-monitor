// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe918ssrf implements security.cwe-918-ssrf.
package cwe918ssrf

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
	// Go: http.Get / http.Post z konkatenacją po dane użytkownika
	regexp.MustCompile(`http\.(?:Get|Post|Head)\(\s*[^)]*(\+\s*\w|fmt\.Sprintf)`),
	// Python: requests.get / urlopen z konkatenacją lub f-string
	regexp.MustCompile(`\b(?:requests|httpx|aiohttp)\.(?:get|post|put|delete|request)\s*\(\s*(?:f["']|["'][^"']*["']\s*\+)`),
	regexp.MustCompile(`\burllib(?:2|\.request)?\.urlopen\s*\(\s*(?:f["']|["'][^"']*["']\s*\+)`),
	// JavaScript / TypeScript: fetch / axios z template literal lub konkatenacją po req
	regexp.MustCompile("fetch\\s*\\(\\s*(?:`[^`]*\\$\\{(?:req\\.|input|user)|[\"'][^\"']*[\"']\\s*\\+\\s*(?:req\\.|user))"),
	regexp.MustCompile(`axios\.(?:get|post|put|delete|request)\s*\(\s*(?:["'][^"']*["']\s*\+|` + "`" + `[^` + "`" + `]*\$\{(?:req\.|user))`),
	// PHP: file_get_contents / curl_exec z $_GET/$_POST w URL
	regexp.MustCompile(`\bfile_get_contents\s*\(\s*\$_(?:GET|POST|REQUEST)`),
	regexp.MustCompile(`\bcurl_setopt\s*\([^,]+,\s*CURLOPT_URL,\s*\$_(?:GET|POST|REQUEST)`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-918-ssrf",
		Title: "Kod wywołuje HTTP z URL budowanym z zewnętrznego wejścia — CWE-918.",
		Standard: "CWE-918: Server-Side Request Forgery (SSRF) " +
			"(https://cwe.mitre.org/data/definitions/918.html); OWASP Top 10 2021 A10:2021-SSRF.",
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
				Message: "Kod wywołuje HTTP z URL budowanym z zewnętrznego wejścia — podatność CWE-918 (SSRF).",
				Fix:     "Waliduj URL przeciwko allowlistcie hostów. Blokuj adresy prywatne (127.0.0.0/8, 10/8, 172.16/12, 192.168/16, 169.254/16, metadata.google.internal). Używaj klienta z timeoutem i wyłączonym `allowedRedirects` dla kontroli przekierowań.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
