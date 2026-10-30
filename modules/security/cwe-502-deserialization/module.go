// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe502deserialization implements security.cwe-502-deserialization.
package cwe502deserialization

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
	// Python: pickle.loads / cPickle.loads / shelve.open na niezaufanym wejściu
	regexp.MustCompile(`\b(?:pickle|cPickle|_pickle|dill|cloudpickle)\.(?:loads?|Unpickler)\s*\(`),
	// Python: yaml.load bez SafeLoader
	regexp.MustCompile(`\byaml\.load\s*\(\s*[^,)]+\s*\)`),
	// JavaScript / TypeScript: eval, Function constructor, vm.runInThisContext
	regexp.MustCompile(`\beval\s*\(`),
	regexp.MustCompile(`new\s+Function\s*\(`),
	regexp.MustCompile(`\bvm\.runIn(?:This|New)Context\s*\(`),
	// PHP: unserialize
	regexp.MustCompile(`\bunserialize\s*\(\s*\$`),
	// Ruby: Marshal.load / YAML.unsafe_load
	regexp.MustCompile(`\bMarshal\.(?:load|restore)\b`),
	regexp.MustCompile(`\bYAML\.(?:unsafe_load|load)\s*\(`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-502-deserialization",
		Title: "Kod deserializuje dane z niezaufanego źródła — CWE-502.",
		Standard: "CWE-502: Deserialization of Untrusted Data " +
			"(https://cwe.mitre.org/data/definitions/502.html); OWASP Top 10 2021 A08:2021-Software and Data Integrity Failures.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Python, classify.JavaScript, classify.TypeScript, classify.Ruby, classify.PHP,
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
				Message: "Kod deserializuje dane niebezpieczną funkcją — podatność CWE-502 (Deserialization of Untrusted Data).",
				Fix:     "Python: użyj json.loads albo yaml.safe_load zamiast pickle/yaml.load. JavaScript: unikaj eval i new Function. PHP: zamiast unserialize użyj json_decode. Ruby: YAML.safe_load zamiast load.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
