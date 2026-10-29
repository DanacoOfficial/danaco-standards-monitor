// Package oneoffscript implements layout.one-off-script.
package oneoffscript

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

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
	path := ctx.Info.Path
	if ctx.Event.Object.PreviousContent != nil {
		return nil
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	}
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
		if root != "" && (path == root || strings.HasPrefix(path, strings.TrimSuffix(root, "/")+"/")) {
			return true
		}
	}
	return inOrganizationRepository(filepath.Dir(path), m.Network["github_organization"])
}

// inOrganizationRepository reports whether dir is inside a git working tree whose origin belongs to the organization.
func inOrganizationRepository(dir, organization string) bool {
	if organization == "" {
		return false
	}
	for current := dir; ; current = filepath.Dir(current) {
		config := filepath.Join(current, ".git", "config")
		if data, err := os.ReadFile(config); err == nil {
			text := string(data)
			return strings.Contains(text, "github.com/"+organization+"/") || strings.Contains(text, "github.com:"+organization+"/")
		}
		if current == filepath.Dir(current) {
			return false
		}
	}
}

func init() { registry.Register(rule{}) }
