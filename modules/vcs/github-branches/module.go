// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package githubbranches implements vcs.github-branches.
package githubbranches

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
		ID:            "vcs.github-branches",
		Title:         "Repozytorium GitHub ma tylko gałąź main i najwyżej jedną gałąź roboczą.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.2; decyzja Danaco Official z 2026-12-05",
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
	body, err := ctx.Probe.GitHub("repos/" + name + "/branches?per_page=100")
	if err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: nie można odczytać gałęzi z GitHub (%v).", name, err), Fix: "Sprawdź logowanie gh i dostęp do repozytorium."}}
	}
	var branches []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &branches); err != nil {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s: odpowiedź GitHub o gałęziach jest nieczytelna.", name), Fix: "Powtórz kontrolę."}}
	}
	var work []string
	for _, branch := range branches {
		if branch.Name != "main" {
			work = append(work, branch.Name)
		}
	}
	if len(work) > 1 {
		return []module.Result{{Path: repositoryPath, Message: fmt.Sprintf("Repozytorium %s ma na GitHub %d gałęzi roboczych (%s); dozwolona jest najwyżej jedna.", name, len(work), strings.Join(work, ", ")),
			Fix: "Scal albo usuń zbędne gałęzie; po scaleniu GitHub usuwa gałąź automatycznie."}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
