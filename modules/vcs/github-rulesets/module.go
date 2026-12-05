// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package githubrulesets implements vcs.github-rulesets.
package githubrulesets

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "vcs.github-rulesets",
		Title:         "Na gałąź main działają zasady: wymagany PR, kolejka scalania, zakaz usunięcia i force-push.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 6 i 7.2; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanRemote}}},
		NeedsManifest: true,
		NeedsProbe:    true,
	}
}

// repository returns owner/name of the GitHub repository of the project and its directory.
func repository(ctx *module.Context) (string, string, bool) {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return "", "", false
	}
	repositories := projectscan.Repositories(project)
	if len(repositories) != 1 {
		return "", "", false
	}
	name, err := projectscan.GitHubName(ctx.Probe, repositories[0])
	if err != nil {
		return "", repositories[0], true
	}
	return name, repositories[0], true
}

var required = []string{"pull_request", "merge_queue", "deletion", "non_fast_forward"}

func (rule) Check(ctx *module.Context) []module.Result {
	name, repositoryPath, ok := repository(ctx)
	if !ok {
		return nil
	}
	if name == "" {
		return []module.Result{{Path: repositoryPath, Message: "Repozytorium nie ma adresu origin na GitHub.", Fix: "Ustaw origin na repozytorium DanacoOfficial."}}
	}
	body, err := ctx.Probe.GitHub("repos/" + name + "/rules/branches/main")
	if err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać zasad gałęzi main (%v).", name, err), Fix: "Sprawdź logowanie gh i dostęp do repozytorium."}}
	}
	var rules []struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(body, &rules); err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: odpowiedź GitHub o zasadach jest nieczytelna.", name), Fix: "Powtórz kontrolę."}}
	}
	present := map[string]bool{}
	for _, rule := range rules {
		present[rule.Type] = true
	}
	var missing []string
	for _, kind := range required {
		if !present[kind] {
			missing = append(missing, kind)
		}
	}
	if len(missing) > 0 {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: na gałąź main nie działają zasady %s.", name, strings.Join(missing, ", ")),
			Fix: "Zastosuj zestawy reguł „Ochrona main i wydań” oraz „Kolejka scalania”; repozytorium z szablonu dostaje je od GitRepositoryCreate."}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
