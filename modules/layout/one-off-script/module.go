// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package oneoffscript implements layout.one-off-script.
package oneoffscript

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var originURL = regexp.MustCompile(`(?i)url\s*=\s*.*?(?:github\.com[:/])([^/\s"']+)/`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "layout.one-off-script",
		Title:       "Nowy skrypt powstaje wyłącznie w budowanym projekcie, nie jako skrypt jednorazowy.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: zakaz tworzenia własnych skryptów, jednorazowych testów i mini-programów poza budowanym projektem.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite},
			FileTypes: []classify.FileType{
				classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript, classify.Ruby, classify.Perl, classify.PHP,
			},
		}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Object.PreviousContent != nil {
		return nil
	}
	path := ctx.Info.Path
	if insideProject(path, ctx.Manifest) {
		return nil
	}
	return []module.Result{{
		Message: "Skrypt " + path + " powstaje poza budowanym projektem; własne skrypty, jednorazowe testy i mini-programy są zakazane.",
		Fix:     "Wykonaj czynność istniejącym programem albo dodaj kod do repozytorium budowanego projektu (z testami w jego zestawie).",
	}}
}

func insideProject(path string, m *manifest.Manifest) bool {
	roots := append([]string{m.Paths.ConfigRepo}, m.WriteZones.ProjectRoots...)
	for _, root := range roots {
		if root == "" {
			continue
		}
		rootClean := strings.TrimSuffix(root, "/")
		if path == rootClean || strings.HasPrefix(path, rootClean+"/") {
			return true
		}
	}
	return inOrganizationRepository(filepath.Dir(path), m.Network["github_organization"])
}

// inOrganizationRepository bada plik .git/config, szukając konfiguracji remote
// z adresem URL należącym do organizacji; wyszukuje url w sekcji [remote "..."].
func inOrganizationRepository(dir, organization string) bool {
	if organization == "" {
		return false
	}
	for current := dir; ; current = filepath.Dir(current) {
		if url := readRemoteURL(filepath.Join(current, ".git", "config")); url != "" {
			match := originURL.FindStringSubmatch(url)
			if match != nil && strings.EqualFold(match[1], organization) {
				return true
			}
			return false
		}
		if current == filepath.Dir(current) {
			return false
		}
	}
}

// readRemoteURL czyta klucz url z sekcji [remote "..."] pliku .git/config.
func readRemoteURL(configPath string) string {
	file, err := os.Open(configPath)
	if err != nil {
		return ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	inRemote := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			inRemote = strings.HasPrefix(line, "[remote ")
			continue
		}
		if !inRemote {
			continue
		}
		if match := originURL.FindString(line); match != "" {
			return match
		}
	}
	return ""
}

func init() { registry.Register(rule{}) }
