// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package openapiform implements config.openapi-form.
package openapiform

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var openapiVersion = regexp.MustCompile(`^3\.(?:0|1)\.\d+$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "config.openapi-form",
		Title: "Plik OpenAPI ma pole `openapi` w wersji 3.0.x lub 3.1.x oraz `info.title` i `info.version`.",
		Standard: "OpenAPI Specification 3.1.0 (https://spec.openapis.org/oas/v3.1.0); " +
			"wymagane pola: openapi (version), info (title, version), paths.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.YAML, classify.JSON},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !isOpenAPIFile(ctx.Event.Object.Path) {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	if ctx.Info.FileType == classify.JSON {
		return checkJSON(text)
	}
	return checkYAML(text)
}

func checkJSON(text string) []module.Result {
	var spec map[string]any
	if err := json.Unmarshal([]byte(text), &spec); err != nil {
		return nil
	}
	return checkFields(spec)
}

func checkYAML(text string) []module.Result {
	fields := map[string]string{}
	infoBlock := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimRight(line, " \t")
		if strings.HasPrefix(trimmed, "openapi:") {
			fields["openapi"] = strings.TrimSpace(strings.TrimPrefix(trimmed, "openapi:"))
		}
		if strings.HasPrefix(trimmed, "info:") {
			infoBlock = true
			continue
		}
		if infoBlock && (strings.HasPrefix(trimmed, "  title:") || strings.HasPrefix(trimmed, "\ttitle:")) {
			fields["info.title"] = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(trimmed, "  title:"), "\ttitle:"))
		}
		if infoBlock && (strings.HasPrefix(trimmed, "  version:") || strings.HasPrefix(trimmed, "\tversion:")) {
			fields["info.version"] = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(trimmed, "  version:"), "\tversion:"))
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, " ") && !strings.HasPrefix(trimmed, "\t") && !strings.HasPrefix(trimmed, "info:") {
			infoBlock = false
		}
	}
	return validateFields(fields)
}

func checkFields(spec map[string]any) []module.Result {
	fields := map[string]string{}
	if v, ok := spec["openapi"].(string); ok {
		fields["openapi"] = v
	}
	if info, ok := spec["info"].(map[string]any); ok {
		if v, ok := info["title"].(string); ok {
			fields["info.title"] = v
		}
		if v, ok := info["version"].(string); ok {
			fields["info.version"] = v
		}
	}
	return validateFields(fields)
}

func validateFields(fields map[string]string) []module.Result {
	var results []module.Result
	ver, hasVer := fields["openapi"]
	if !hasVer || ver == "" {
		results = append(results, module.Result{
			Message: "Plik OpenAPI nie zawiera pola `openapi` z wersją.",
			Fix:     "Dopisz `openapi: 3.1.0` jako pierwsze pole dokumentu.",
		})
	} else if !openapiVersion.MatchString(ver) {
		results = append(results, module.Result{
			Message: "Pole `openapi: " + ver + "` nie ma wersji 3.0.x ani 3.1.x — OpenAPI 3.1.0 wymaga `3.0.x` lub `3.1.x`.",
			Fix:     "Ustaw wersję na `3.0.0`, `3.0.3`, `3.1.0`.",
		})
	}
	if _, ok := fields["info.title"]; !ok {
		results = append(results, module.Result{
			Message: "Pole `info.title` jest wymagane — OpenAPI 3.1.0.",
			Fix:     "Dopisz w sekcji `info` pole `title: Nazwa API`.",
		})
	}
	if _, ok := fields["info.version"]; !ok {
		results = append(results, module.Result{
			Message: "Pole `info.version` jest wymagane — OpenAPI 3.1.0.",
			Fix:     "Dopisz w sekcji `info` pole `version: 1.0.0`.",
		})
	}
	return results
}

func isOpenAPIFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return base == "openapi.yaml" || base == "openapi.yml" || base == "openapi.json" ||
		strings.HasSuffix(base, ".openapi.yaml") || strings.HasSuffix(base, ".openapi.json")
}

func init() { registry.Register(rule{}) }
