// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cwe611xxe implements security.cwe-611-xxe.
package cwe611xxe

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
	// Python: lxml.etree.parse / fromstring bez resolve_entities=False
	regexp.MustCompile(`lxml\.etree\.(?:parse|fromstring|XMLParser)\s*\(`),
	// Python: xml.etree bez defusedxml
	regexp.MustCompile(`xml\.etree\.ElementTree\.(?:parse|fromstring)\s*\(`),
	// Python: xml.sax.make_parser bez defusedxml
	regexp.MustCompile(`xml\.sax\.make_parser\s*\(`),
	// Java/Kotlin: DocumentBuilderFactory bez setFeature(FEATURE_SECURE_PROCESSING)
	regexp.MustCompile(`DocumentBuilderFactory\.newInstance\s*\(\s*\)`),
	regexp.MustCompile(`SAXParserFactory\.newInstance\s*\(\s*\)`),
	// PHP: libxml bez LIBXML_NONET
	regexp.MustCompile(`\b(?:simplexml_load_(?:file|string)|DOMDocument(?:::|->)load(?:XML)?)\s*\(`),
	// Ruby: Nokogiri::XML bez noent
	regexp.MustCompile(`Nokogiri::XML\.parse\s*\([^)]*\bnoent\s*=\s*true`),
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "security.cwe-611-xxe",
		Title: "Kod parsuje XML bez wyłączenia zewnętrznych encji — CWE-611.",
		Standard: "CWE-611: Improper Restriction of XML External Entity Reference " +
			"(https://cwe.mitre.org/data/definitions/611.html); OWASP Top 10 2017 A04 (teraz w A05:2021-Security Misconfiguration); " +
			"OWASP ASVS 4.0.3 V5.5.2.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Python, classify.PHP, classify.Ruby, classify.JavaScript, classify.TypeScript,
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
				Message: "Kod parsuje XML bez wyłączenia zewnętrznych encji — podatność CWE-611 (XXE).",
				Fix:     "Python: użyj `defusedxml` zamiast `xml.etree` i `lxml`. Java: `factory.setFeature(\"http://apache.org/xml/features/disallow-doctype-decl\", true)`. PHP: `libxml_disable_entity_loader(true)` (do PHP 7.4) albo `LIBXML_NONET | LIBXML_NOENT`.",
				Line:    textutil.LineOf(text, loc[0]),
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
