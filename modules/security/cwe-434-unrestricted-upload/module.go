// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe434unrestrictedupload implements security.cwe-434-unrestricted-upload.
package cwe434unrestrictedupload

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
	// Go: zapis pliku z nazwy od użytkownika bez walidacji rozszerzenia
	regexp.MustCompile(`(?:os\.Create|ioutil\.WriteFile|os\.WriteFile)\s*\([^)]*(?:\.(?:Filename|FileName)|FileHeader\.Filename)`),
	// Python: file.save(secure_filename(file.filename)) bez whitelist rozszerzeń
	regexp.MustCompile(`\.save\s*\(\s*(?:["'][^"']*["']\s*\+\s*)?(?:request\.files|request\.FILES|flask\.request)`),
	regexp.MustCompile(`\.save\s*\(\s*secure_filename\s*\([^)]+\)\s*\)`),
	// PHP: move_uploaded_file bez walidacji
	regexp.MustCompile(`\bmove_uploaded_file\s*\(\s*\$_FILES\[[^]]+\]\['tmp_name'\]\s*,`),
	// Node.js (multer / formidable): dest przyjmujący req.file.originalname bez whitelist
	regexp.MustCompile(`(?:writeFileSync|createWriteStream|rename)\s*\(\s*[^,)]*req\.file\.originalname`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-434-unrestricted-upload",
		Title: "Kod zapisuje przesłany plik bez walidacji rozszerzenia i typu — CWE-434.",
		Standard: "CWE-434: Unrestricted Upload of File with Dangerous Type " +
			"(https://cwe.mitre.org/data/definitions/434.html); OWASP Top 10 2021 A04:2021-Insecure Design; " +
			"OWASP ASVS 4.0.3 V12.1 File Upload.",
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
				Message: "Kod zapisuje przesłany plik bez walidacji rozszerzenia i typu — podatność CWE-434 (Unrestricted Upload).",
				Fix:     "Przed zapisem waliduj: (1) rozszerzenie z allowlisty, (2) MIME type przez `file(1)` lub `mimetypes`, (3) rozmiar pliku, (4) nazwa pliku generowana przez program (UUID), nie z klienta.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
