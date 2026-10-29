// Package branchnameform implements vcs.branch-name-form.
package branchnameform

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// branchArg wyłapuje nazwę nowej gałęzi tworzonej przez `git checkout -b`,
// `git switch -c` albo `git branch <nazwa>`.
var branchArg = regexp.MustCompile(`\bgit\s+(?:checkout\s+-b|switch\s+-c|branch)\s+([^\s]+)`)

// allowedBranch pokrywa `main`, `master`, `trunk` oraz formy `typ/<slug>` z typem Conventional Commits.
var allowedBranch = regexp.MustCompile(`^(?:main|master|trunk|HEAD)$|^(?:feat|fix|docs|chore|refactor|perf|test|ci|build|release|hotfix|revert)/[a-z0-9][a-z0-9._-]*$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.branch-name-form",
		Title:       "Nazwa gałęzi git ma postać typ/slug (feat/, fix/, release/, hotfix/, …) albo jest głównym pniem.",
		Standard:    "Konwencja Danaco: gałęzie krótkotrwałe żyją w formie `typ/<slug>` z typem Conventional Commits; `main` jest pniem.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.ShellCommand}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	command := ctx.Event.Object.Command
	match := branchArg.FindStringSubmatch(command)
	if match == nil {
		return nil
	}
	name := match[1]
	if allowedBranch.MatchString(name) {
		return nil
	}
	return []module.Result{{
		Message: "Nazwa gałęzi git „" + name + "” nie trzyma formy (typ/slug z typem Conventional Commits, albo main/master/trunk).",
		Fix:     "Zapisz nazwę w formie `feat/<slug>`, `fix/<slug>`, `release/<slug>`, `hotfix/<slug>`; slug z liter ASCII, cyfr, kropek, podkreśleń i myślników.",
	}}
}

func init() { registry.Register(rule{}) }
