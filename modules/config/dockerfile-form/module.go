// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package dockerfileform implements config.dockerfile-form.
package dockerfileform

import (
	"path"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	stageSeparator = regexp.MustCompile(`(?mi)^\s*FROM\s+\S+`)
	userDirective  = regexp.MustCompile(`(?mi)^\s*USER\s+(\S+)`)
	healthDirecti  = regexp.MustCompile(`(?mi)^\s*HEALTHCHECK\s+(\S.*)$`)
)

// recognizedSuffixes to rozszerzenia Dockerfile uznawane za warianty, które moduł sprawdza.
var recognizedSuffixes = map[string]bool{
	"dev":        true,
	"prod":       true,
	"production": true,
	"staging":    true,
	"test":       true,
	"ci":         true,
	"base":       true,
	"runtime":    true,
	"builder":    true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.dockerfile-form",
		Title:       "Dockerfile ustawia konto nie-root instrukcją USER w ostatnim etapie i deklaruje HEALTHCHECK.",
		Standard:    "Standard konteneryzacji Danaco: obraz uruchamia proces jako konto nie-root; obraz wystawiający usługi zgłasza stan przez HEALTHCHECK (nie NONE).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !isDockerfile(ctx.Event.Object.Path) {
		return nil
	}
	text, _ := ctx.Content()
	finalStage := lastStage(text)
	var results []module.Result
	if effective := effectiveUser(finalStage); isRootUser(effective) {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " uruchamia ostatni etap jako konto root (USER " + effective + ").",
			Fix:     "Dodaj przed `ENTRYPOINT`/`CMD` ostatniego etapu instrukcję `USER <nazwa>` wskazującą konto nie-root założone wcześniej, np. `USER danaco`.",
		})
	}
	if !hasHealthcheck(finalStage) {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " nie zawiera instrukcji `HEALTHCHECK` albo wyłącza ją wartością NONE.",
			Fix:     "Dodaj `HEALTHCHECK CMD <polecenie>` zgłaszający stan usługi; obraz niezgłaszający stanu nie podlega automatycznemu rozpoznaniu niedostępności.",
		})
	}
	return results
}

func isDockerfile(filePath string) bool {
	base := path.Base(filePath)
	if base == "Dockerfile" {
		return true
	}
	lower := strings.ToLower(base)
	if strings.HasSuffix(lower, ".dockerfile") && lower != ".dockerfile" {
		return true
	}
	if !strings.HasPrefix(base, "Dockerfile.") {
		return false
	}
	suffix := strings.ToLower(strings.TrimPrefix(base, "Dockerfile."))
	return recognizedSuffixes[suffix]
}

func lastStage(text string) string {
	indexes := stageSeparator.FindAllStringIndex(text, -1)
	if len(indexes) == 0 {
		return text
	}
	return text[indexes[len(indexes)-1][0]:]
}

func effectiveUser(stage string) string {
	matches := userDirective.FindAllStringSubmatch(stage, -1)
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1][1]
}

func isRootUser(user string) bool {
	if user == "" {
		return true
	}
	name := user
	if colon := strings.IndexByte(user, ':'); colon >= 0 {
		name = user[:colon]
	}
	return name == "root" || name == "0"
}

func hasHealthcheck(text string) bool {
	for _, match := range healthDirecti.FindAllStringSubmatch(text, -1) {
		remainder := strings.TrimSpace(match[1])
		if strings.EqualFold(remainder, "NONE") {
			continue
		}
		return true
	}
	return false
}

func init() { registry.Register(rule{}) }
