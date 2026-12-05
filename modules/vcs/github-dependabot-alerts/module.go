// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package githubalerts implements vcs.github-dependabot-alerts.
package githubalerts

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
		ID:            "vcs.github-dependabot-alerts",
		Title:         "Repozytorium GitHub nie ma otwartych alertów Dependabot.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 6; decyzja Danaco Official z 2026-12-05",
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
	body, err := ctx.Probe.GitHub("repos/" + name + "/dependabot/alerts?state=open&per_page=100")
	if err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: alerty Dependabot są niedostępne (%v).", name, err),
			Fix: "Włącz alerty Dependabot i wykres zależności repozytorium."}}
	}
	var alerts []json.RawMessage
	if err := json.Unmarshal(body, &alerts); err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: odpowiedź GitHub o alertach jest nieczytelna.", name), Fix: "Powtórz kontrolę."}}
	}
	if len(alerts) > 0 {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s ma %d otwartych alertów Dependabot.", name, len(alerts)),
			Fix: "Zaktualizuj zależności (PR Dependabot) albo odrzuć alert z uzasadnieniem."}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
