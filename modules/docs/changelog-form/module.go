// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package changelogform implements docs.changelog-form.
package changelogform

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	changelogTitle = regexp.MustCompile(`^# Changelog\s*$`)
	releaseHeader  = regexp.MustCompile(`^##\s*\[([^\]]+)\](?:\s*[-–]\s*(\d{4}-\d{2}-\d{2}))?\s*$`)
	sectionHeader  = regexp.MustCompile(`^###\s+(Added|Changed|Deprecated|Removed|Fixed|Security)\s*$`)
	semver         = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)` +
		`(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	linkRef = regexp.MustCompile(`^\[([^\]]+)\]:\s+\S+\s*$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.changelog-form",
		Title: "Plik CHANGELOG.md jest w formacie Keep a Changelog 1.1.0 i SemVer 2.0.0.",
		Standard: "Keep a Changelog, wersja 1.1.0 (https://keepachangelog.com/en/1.1.0/); " +
			"Semantic Versioning 2.0.0 (https://semver.org/spec/v2.0.0.html) dla pola wersji.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Base != "CHANGELOG.md" {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	var results []module.Result
	results = append(results, checkTitle(lines)...)
	releases, releaseResults := checkReleases(lines)
	results = append(results, releaseResults...)
	results = append(results, checkSections(lines)...)
	results = append(results, checkLinkRefs(lines, releases)...)
	return results
}

func checkTitle(lines []string) []module.Result {
	if len(lines) == 0 || !changelogTitle.MatchString(lines[0]) {
		return []module.Result{{
			Message: "Plik nie zaczyna się nagłówkiem `# Changelog`.",
			Fix:     "Pierwszym wierszem pliku zrób `# Changelog`.",
			Line:    1,
		}}
	}
	headEnd := 20
	if len(lines) < headEnd {
		headEnd = len(lines)
	}
	head := strings.Join(lines[:headEnd], "\n")
	var out []module.Result
	if !strings.Contains(head, "keepachangelog.com") {
		out = append(out, module.Result{
			Message: "W nagłówku pliku nie ma odwołania do Keep a Changelog.",
			Fix:     "Dopisz w opisie: The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).",
			Line:    1,
		})
	}
	if !strings.Contains(head, "semver.org") {
		out = append(out, module.Result{
			Message: "W nagłówku pliku nie ma odwołania do Semantic Versioning.",
			Fix:     "Dopisz w opisie: this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).",
			Line:    1,
		})
	}
	return out
}

func checkReleases(lines []string) ([]string, []module.Result) {
	var releases []string
	var out []module.Result
	for i, line := range lines {
		if !strings.HasPrefix(line, "## ") {
			continue
		}
		m := releaseHeader.FindStringSubmatch(line)
		if m == nil {
			out = append(out, module.Result{
				Message: "Nagłówek wydania w wierszu " + strconv.Itoa(i+1) + " nie pasuje do wzorca `## [X.Y.Z] - RRRR-MM-DD` ani `## [Unreleased]`.",
				Fix:     "Nadaj formę `## [MAJOR.MINOR.PATCH] - RRRR-MM-DD` albo `## [Unreleased]`.",
				Line:    i + 1,
			})
			continue
		}
		version, date := m[1], m[2]
		releases = append(releases, version)
		if version == "Unreleased" {
			continue
		}
		if !semver.MatchString(version) {
			out = append(out, module.Result{
				Message: "Wersja `" + version + "` w wierszu " + strconv.Itoa(i+1) + " nie jest zgodna z Semantic Versioning 2.0.0.",
				Fix:     "Nadaj wersji formę MAJOR.MINOR.PATCH, opcjonalnie z pre-release i build.",
				Line:    i + 1,
			})
		}
		if date == "" {
			out = append(out, module.Result{
				Message: "Wydanie `" + version + "` w wierszu " + strconv.Itoa(i+1) + " nie ma daty.",
				Fix:     "Dopisz datę ISO 8601 po myślniku: `## [" + version + "] - RRRR-MM-DD`.",
				Line:    i + 1,
			})
		}
	}
	return releases, out
}

func checkSections(lines []string) []module.Result {
	var out []module.Result
	for i, line := range lines {
		if !strings.HasPrefix(line, "### ") {
			continue
		}
		if !sectionHeader.MatchString(line) {
			out = append(out, module.Result{
				Message: "Sekcja w wierszu " + strconv.Itoa(i+1) + " nie jest jedną z: Added, Changed, Deprecated, Removed, Fixed, Security.",
				Fix:     "Użyj jednego ze standardowych nagłówków Keep a Changelog 1.1.0.",
				Line:    i + 1,
			})
		}
	}
	return out
}

func checkLinkRefs(lines []string, releases []string) []module.Result {
	refs := map[string]bool{}
	for _, line := range lines {
		if m := linkRef.FindStringSubmatch(line); m != nil {
			refs[m[1]] = true
		}
	}
	if len(refs) == 0 && len(releases) > 0 {
		return []module.Result{{
			Message: "Plik CHANGELOG.md nie zawiera sekcji linków referencyjnych wymaganej przez Keep a Changelog 1.1.0 (wszystkie " + strconv.Itoa(len(releases)) + " wydań bez linków).",
			Fix:     "Dopisz na końcu linki referencyjne porównania commitów: `[<wersja>]: <URL>`.",
		}}
	}
	var out []module.Result
	for _, release := range releases {
		if !refs[release] {
			out = append(out, module.Result{
				Message: "Wydanie `" + release + "` nie ma linku referencyjnego na końcu pliku.",
				Fix:     "Dopisz `[" + release + "]: <URL porównania commitów>` w sekcji linków.",
			})
		}
	}
	return out
}

func init() { registry.Register(rule{}) }
