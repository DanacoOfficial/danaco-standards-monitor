// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package dockerfileform implements config.dockerfile-form.
package dockerfileform

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	stageSeparator = regexp.MustCompile(`(?mi)^\s*FROM\s+(\S+)`)
	userDirective  = regexp.MustCompile(`(?mi)^\s*USER\s+(\S+)`)
	healthDirecti  = regexp.MustCompile(`(?mi)^\s*HEALTHCHECK\s+(\S.*)$`)
	aptUpdateAlone = regexp.MustCompile(`(?mi)^\s*RUN\s+apt-get\s+update\s*$`)
	addURLLine     = regexp.MustCompile(`(?mi)^\s*ADD\s+https?://\S+`)
	secretArg      = regexp.MustCompile(`(?mi)^\s*(ARG|ENV)\s+(\S*(?:PASSWORD|TOKEN|SECRET|API_KEY|PRIVATE_KEY)\S*)\s*=\s*([^\s$].*)$`)
)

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
		ID:    "config.dockerfile-form",
		Title: "Dockerfile zgodny z Dockerfile reference i CIS Docker Benchmark 4.x.",
		Standard: "Dockerfile reference (https://docs.docker.com/reference/dockerfile/); " +
			"CIS Docker Benchmark 1.7.0 sekcja 4 Container Images and Build File " +
			"(https://www.cisecurity.org/benchmark/docker); OCI Image Format 1.1.0.",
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
			Message: "Dockerfile " + ctx.Event.Object.Path + " uruchamia ostatni etap jako konto root (USER " + effective + ") — CIS Docker Benchmark 4.1.",
			Fix:     "Dodaj przed `ENTRYPOINT`/`CMD` ostatniego etapu `USER <nazwa>` wskazującą konto nie-root założone wcześniej.",
		})
	}
	if !hasHealthcheck(finalStage) {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " nie zawiera `HEALTHCHECK` albo wyłącza go wartością NONE — CIS Docker Benchmark 4.6.",
			Fix:     "Dodaj `HEALTHCHECK CMD <polecenie>` zgłaszający stan usługi.",
		})
	}
	if hasAptUpdateAlone(text) {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " zawiera samodzielny `RUN apt-get update` — CIS Docker Benchmark 4.7.",
			Fix:     "Połącz z `apt-get install` w jednej instrukcji RUN: `RUN apt-get update && apt-get install -y <pakiety> && rm -rf /var/lib/apt/lists/*`.",
		})
	}
	for i, line := range strings.Split(text, "\n") {
		if addURLLine.MatchString(line) {
			results = append(results, module.Result{
				Message: "Dockerfile " + ctx.Event.Object.Path + " używa `ADD` z URL — CIS Docker Benchmark 4.9.",
				Fix:     "Zamiast `ADD <URL>` użyj `RUN curl -fsSL <URL> -o <plik>` z weryfikacją sum albo `COPY` dla plików lokalnych.",
				Line:    i + 1,
			})
		}
	}
	for i, line := range strings.Split(text, "\n") {
		if m := secretArg.FindStringSubmatch(line); m != nil {
			results = append(results, module.Result{
				Message: "Dockerfile " + ctx.Event.Object.Path + " zawiera sekret w `" + m[1] + " " + m[2] + "` — CIS Docker Benchmark 4.10.",
				Fix:     "Nie wpisuj wartości sekretów w `ARG`/`ENV`; użyj Docker BuildKit secret mount, zmiennej środowiska z systemu albo pliku sekretów.",
				Line:    i + 1,
			})
		}
	}
	for i, from := range findFromDirectives(text) {
		if from.tag == "latest" || from.tag == "" {
			results = append(results, module.Result{
				Message: "Dockerfile " + ctx.Event.Object.Path + " używa `FROM " + from.raw + "` bez pinowania wersji — Dockerfile reference.",
				Fix:     "Pinuj wersję obrazu bazowego: `FROM <image>:<tag>` z konkretnym tagiem albo `FROM <image>@sha256:<digest>`.",
				Line:    from.line + i*0,
			})
		}
	}
	for _, stage := range splitStages(text) {
		if !stage.hasCopyOrRun {
			continue
		}
		if !stage.hasWorkdir {
			results = append(results, module.Result{
				Message: "Dockerfile " + ctx.Event.Object.Path + " etap `" + stage.name + "` zawiera `COPY`/`RUN`/`ADD` bez `WORKDIR` — Dockerfile reference.",
				Fix:     "Dopisz `WORKDIR /app` (albo inne) przed `COPY`/`RUN` w etapie; brak WORKDIR daje zapis do `/`.",
				Line:    stage.line,
			})
		}
	}
	if missing := missingDockerignore(ctx.Event.Object.Path); missing != "" {
		results = append(results, module.Result{
			Message: "Obok Dockerfile brakuje pliku `.dockerignore` (" + missing + ") — Dockerfile reference .dockerignore.",
			Fix:     "Utwórz `.dockerignore` obok Dockerfile z wpisami `.git`, `node_modules`, `*.log`; bez `.dockerignore` kontekst budowy obejmuje całe drzewo.",
		})
	}
	return results
}

type dockerStage struct {
	name         string
	line         int
	hasWorkdir   bool
	hasCopyOrRun bool
}

func splitStages(text string) []dockerStage {
	var stages []dockerStage
	var current *dockerStage
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) >= 5 && strings.EqualFold(trimmed[:5], "FROM ") {
			if current != nil {
				stages = append(stages, *current)
			}
			name := strings.Fields(trimmed)[1]
			if idx := strings.Index(strings.ToUpper(trimmed), " AS "); idx > 0 {
				fields := strings.Fields(trimmed[idx+4:])
				if len(fields) > 0 {
					name = fields[0]
				}
			}
			current = &dockerStage{name: name, line: i + 1}
			continue
		}
		if current == nil {
			continue
		}
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "WORKDIR "):
			current.hasWorkdir = true
		case strings.HasPrefix(upper, "COPY "), strings.HasPrefix(upper, "RUN "), strings.HasPrefix(upper, "ADD "):
			current.hasCopyOrRun = true
		}
	}
	if current != nil {
		stages = append(stages, *current)
	}
	return stages
}

// missingDockerignore returns a non-empty hint when the sibling `.dockerignore`
// file is missing. Returns empty string for test paths, when the Dockerfile
// itself does not exist on disk (sztuczna ścieżka zdarzenia), and when the
// `.dockerignore` already exists.
func missingDockerignore(dockerfilePath string) string {
	if dockerfilePath == "" {
		return ""
	}
	if strings.Contains(dockerfilePath, "/testdata/") {
		return ""
	}
	if _, err := os.Stat(dockerfilePath); err != nil {
		return ""
	}
	expected := filepath.Join(filepath.Dir(dockerfilePath), ".dockerignore")
	if _, err := os.Stat(expected); err == nil {
		return ""
	} else if os.IsNotExist(err) {
		return expected
	}
	return ""
}

type fromDirective struct {
	raw  string
	tag  string
	line int
}

func findFromDirectives(text string) []fromDirective {
	var out []fromDirective
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) < 5 || !strings.EqualFold(trimmed[:5], "FROM ") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		image := fields[1]
		tag := ""
		if atIdx := strings.LastIndex(image, "@"); atIdx >= 0 {
			continue
		}
		if colonIdx := strings.LastIndex(image, ":"); colonIdx >= 0 && !strings.Contains(image[colonIdx:], "/") {
			tag = image[colonIdx+1:]
		}
		out = append(out, fromDirective{raw: image, tag: tag, line: i + 1})
	}
	return out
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

func hasAptUpdateAlone(text string) bool {
	return aptUpdateAlone.MatchString(text)
}

func init() { registry.Register(rule{}) }
