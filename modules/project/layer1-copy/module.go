// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package layerone implements project.layer1-copy.
package layerone

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "project.layer1-copy",
		Title:         "Kopia warstwy 1 kontroli standardu w repozytorium jest zgodna z wersją wzorcową z manifestu.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 11; decyzja Danaco Official z 2026-12-05 (jedno źródło warstwy 1)",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

var copied = []string{"tools/standard/check-project-standard.py", "tools/standard/polish-members.txt"}

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok || ctx.Manifest.ProjectStandard.Layer1Reference == "" {
		return nil
	}
	reference := ctx.Manifest.ProjectStandard.Layer1Reference
	var results []module.Result
	for _, repository := range projectscan.Repositories(project) {
		name := projectscan.Relative(project, repository)
		if _, err := os.Stat(filepath.Join(repository, ".github", "project-standard.json")); err != nil {
			results = append(results, module.Result{Path: repository, Message: fmt.Sprintf("Repozytorium %s nie ma pliku .github/project-standard.json (konfiguracja warstwy 1).", name),
				Fix: "Wpiąć warstwę 1 z szablonu danaco-repository-template (tools/standard, haki, workflow)."})
		}
		for _, relative := range copied {
			wanted, err := digest(filepath.Join(reference, filepath.Base(relative)))
			if err != nil {
				continue
			}
			actual, err := digest(filepath.Join(repository, relative))
			switch {
			case err != nil:
				results = append(results, module.Result{Path: filepath.Join(repository, relative), Message: fmt.Sprintf("Repozytorium %s nie ma kopii warstwy 1: %s.", name, relative),
					Fix: "Skopiuj katalog tools/standard z szablonu danaco-repository-template."})
			case actual != wanted:
				results = append(results, module.Result{Path: filepath.Join(repository, relative), Message: fmt.Sprintf("Plik %s repozytorium %s różni się od wersji wzorcowej.", relative, name),
					Fix: "Zastąp plik wersją wzorcową; zmiany reguł wprowadza się w programie git/ repozytorium danaco-code-mcp, nie w projekcie."})
			}
		}
	}
	return results
}

func digest(path string) ([32]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}

func init() { registry.Register(rule{}) }
