// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe287weakauthentication implements security.cwe-287-weak-authentication.
package cwe287weakauthentication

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
	// Słabe hashowanie haseł: md5, sha1 na haśle
	regexp.MustCompile(`(?i)(?:crypto/md5|hashlib\.md5|md5sum|md5\s*\()\s*\([^)]*(?:password|haslo|pass)`),
	regexp.MustCompile(`(?i)(?:sha1|hashlib\.sha1)\s*\(\s*[^)]*(?:password|haslo|pass)`),
	// Porównanie haseł zwykłym == (timing attack)
	regexp.MustCompile(`(?:password|haslo|pass|token|hmac|digest)\s*(?:==|!=)\s*(?:["'][^"']+["']|[A-Za-z_][A-Za-z0-9_]*)`),
	// Hardcoded sesyjny sekret: SESSION_SECRET = "..."
	regexp.MustCompile(`(?i)(?:session[_-]?secret|jwt[_-]?secret|csrf[_-]?secret|cookie[_-]?secret)\s*[:=]\s*["'][^"'$]{3,}["']`),
	// JWT: podpisany bez `alg=HS256` (algorithm="none")
	regexp.MustCompile(`(?i)(?:algorithm|alg)\s*[:=]\s*["']?none["']?`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-287-weak-authentication",
		Title: "Kod używa słabego hashu, porównania przez == albo algorytmu `none` — CWE-287.",
		Standard: "CWE-287: Improper Authentication (https://cwe.mitre.org/data/definitions/287.html); " +
			"OWASP Top 10 2021 A07:2021-Identification and Authentication Failures; " +
			"OWASP ASVS 4.0.3 V2.4 Credential Storage.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.JavaScript, classify.TypeScript, classify.PHP, classify.Ruby,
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
				Message: "Kod uwierzytelnia słabym algorytmem lub niebezpiecznym porównaniem — CWE-287.",
				Fix:     "Hashuj hasło przez bcrypt/scrypt/argon2id (nie md5/sha1). Porównuj hashe przez `hmac.compare_digest` (Python), `subtle.ConstantTimeCompare` (Go), `crypto.timingSafeEqual` (Node). JWT alg: HS256/RS256, nigdy `none`.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
