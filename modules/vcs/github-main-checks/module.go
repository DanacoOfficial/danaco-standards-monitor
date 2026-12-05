// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package githubchecks implements vcs.github-main-checks.
package githubchecks

import (
	"encoding/json"
	"fmt"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "vcs.github-main-checks",
		Title:         "Ostatni zakończony przebieg workflow na gałęzi main jest zielony.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.3; decyzja Danaco Official z 2026-12-05",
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

func (rule) Check(ctx *module.Context) []module.Result {
	name, repositoryPath, ok := repository(ctx)
	if !ok {
		return nil
	}
	if name == "" {
		return []module.Result{{Path: repositoryPath, Message: "Repozytorium nie ma adresu origin na GitHub.", Fix: "Ustaw origin na repozytorium DanacoOfficial."}}
	}
	body, err := ctx.Probe.GitHub("repos/" + name + "/actions/runs?branch=main&status=completed&per_page=5")
	if err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać przebiegów workflow (%v).", name, err), Fix: "Sprawdź logowanie gh i dostęp do repozytorium."}}
	}
	var runs struct {
		Total int `json:"total_count"`
		Runs  []struct {
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
		} `json:"workflow_runs"`
	}
	if err := json.Unmarshal(body, &runs); err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: odpowiedź GitHub o przebiegach jest nieczytelna.", name), Fix: "Powtórz kontrolę."}}
	}
	if len(runs.Runs) == 0 {
		return nil
	}
	if latest := runs.Runs[0]; latest.Conclusion != "success" && latest.Conclusion != "skipped" && latest.Conclusion != "neutral" {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: ostatni przebieg %s na main zakończył się wynikiem %s.", name, shorten(latest.Name), latest.Conclusion),
			Fix: "Napraw przyczynę niepowodzenia zmianą przez PR; main ma być zielony."}}
	}
	return nil
}

func shorten(text string) string {
	if runes := []rune(text); len(runes) > 60 {
		return string(runes[:60]) + "…"
	}
	return text
}

func init() { registry.Register(rule{}) }
