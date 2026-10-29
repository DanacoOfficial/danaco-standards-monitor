// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package branchnameform implements vcs.branch-name-form.
package branchnameform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	gitCommand    = regexp.MustCompile(`(?:^|[\n;&|]\s*)git\s+((?:checkout|switch|branch)\b[^\n;&|]*)`)
	allowedBranch = regexp.MustCompile(`^(?:main|master|trunk|HEAD)$|^(?:feat|fix|docs|chore|refactor|perf|test|ci|build|release|hotfix|revert)/[a-z0-9][a-z0-9._-]*$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.branch-name-form",
		Title:       "Nazwa nowej gałęzi git ma postać typ/slug (feat/, fix/, release/, hotfix/, …) albo jest głównym pniem.",
		Standard:    "Konwencja Danaco: gałęzie krótkotrwałe żyją w formie `typ/<slug>` z typem Conventional Commits; `main` jest pniem.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.ShellCommand}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	command := ctx.Event.Object.Command
	var results []module.Result
	for _, match := range gitCommand.FindAllStringSubmatch(command, -1) {
		branch, ok := branchNameFromCommand(match[1])
		if !ok {
			continue
		}
		if allowedBranch.MatchString(branch) {
			continue
		}
		results = append(results, module.Result{
			Message: "Nazwa gałęzi git „" + branch + "” nie odpowiada formie typ/slug z typem Conventional Commits ani pniom main/master/trunk.",
			Fix:     "Zapisz nazwę w formie `<typ>/<slug>` z typem Conventional Commits (feat, fix, docs, chore, refactor, perf, test, ci, build, release, hotfix, revert); slug zapisany małymi literami ASCII, cyframi i znakami `.`, `_`, `-`, zaczynający się od litery albo cyfry.",
		})
		if len(results) == 3 {
			break
		}
	}
	return results
}

// branchNameFromCommand analizuje argumenty podpoleceń git tworzących gałąź:
// `checkout -b|-B <nazwa>`, `switch -c|-C|--create|--force-create <nazwa>`, `branch -m <nazwa>`.
func branchNameFromCommand(args string) (string, bool) {
	fields := strings.Fields(args)
	if len(fields) < 2 {
		return "", false
	}
	sub := fields[0]
	rest := fields[1:]
	switch sub {
	case "checkout":
		return argAfter(rest, map[string]bool{"-b": true, "-B": true, "--track": false})
	case "switch":
		return argAfter(rest, map[string]bool{"-c": true, "-C": true, "--create": true, "--force-create": true})
	case "branch":
		return branchArg(rest)
	}
	return "", false
}

func argAfter(fields []string, flags map[string]bool) (string, bool) {
	for i, token := range fields {
		if flags[token] && i+1 < len(fields) {
			return fields[i+1], true
		}
	}
	return "", false
}

// branchArg obsługuje `git branch <nazwa>` i `git branch -m <nazwa>` (rename);
// odfiltrowuje polecenia odczytowe (-a, -r, -v, -vv, --list, --show-current, --help, --merged, --no-merged).
func branchArg(fields []string) (string, bool) {
	readOnly := map[string]bool{
		"-a": true, "-r": true, "-v": true, "-vv": true,
		"--list": true, "--show-current": true, "--help": true,
		"--merged": true, "--no-merged": true, "--contains": true,
	}
	for _, f := range fields {
		if readOnly[f] {
			return "", false
		}
	}
	for i, token := range fields {
		if token == "-m" || token == "-M" {
			if i+1 < len(fields) {
				return fields[i+1], true
			}
			return "", false
		}
		if token == "-d" || token == "-D" {
			return "", false
		}
	}
	if strings.HasPrefix(fields[0], "-") {
		return "", false
	}
	return fields[0], true
}

func init() { registry.Register(rule{}) }
