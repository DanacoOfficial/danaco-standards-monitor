// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package githubproperties implements vcs.github-properties.
package githubproperties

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
		ID:            "vcs.github-properties",
		Title:         "Repozytorium GitHub ma ustawioną właściwość profil.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 2.3; decyzja Danaco Official z 2026-12-05",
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
	body, err := ctx.Probe.GitHub("repos/" + name + "/properties/values")
	if err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać właściwości (%v).", name, err), Fix: "Sprawdź logowanie gh i dostęp do repozytorium."}}
	}
	var values []struct {
		Name  string `json:"property_name"`
		Value any    `json:"value"`
	}
	if err := json.Unmarshal(body, &values); err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: odpowiedź GitHub o właściwościach jest nieczytelna.", name), Fix: "Powtórz kontrolę."}}
	}
	for _, value := range values {
		if value.Name == "profil" && value.Value != nil && value.Value != "" {
			return nil
		}
	}
	return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s nie ma ustawionej właściwości profil.", name),
		Fix: "Ustaw właściwość profil (aplikacja, usluga, wieloskladnikowy, biblioteka, konfiguracja, archiwum)."}}
}

func init() { registry.Register(rule{}) }
