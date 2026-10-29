// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package all

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
)

// TestModuleLayout enforces docs/module-standard.md for every module directory and registered module.
func TestModuleLayout(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "*", "*", "module.go"))
	if err != nil {
		t.Fatal(err)
	}
	onDisk := map[string]string{}
	for _, file := range dirs {
		dir := filepath.Dir(file)
		id := filepath.Base(filepath.Dir(dir)) + "." + filepath.Base(dir)
		onDisk[id] = dir
		for _, required := range []string{"README.md", "module_test.go"} {
			if _, err := os.Stat(filepath.Join(dir, required)); err != nil {
				t.Errorf("%s: brak pliku %s", id, required)
			}
		}
		for _, kind := range []string{"pass", "fail"} {
			examples, _ := filepath.Glob(filepath.Join(dir, "testdata", kind, "*.event.json"))
			if len(examples) == 0 {
				t.Errorf("%s: brak przykładów w testdata/%s", id, kind)
			}
		}
	}
	registered := map[string]bool{}
	for _, m := range registry.All() {
		id := m.Meta().ID
		registered[id] = true
		if _, ok := onDisk[id]; !ok {
			t.Errorf("moduł %s nie ma katalogu modules/%s", id, strings.Replace(id, ".", "/", 1))
		}
	}
	for id := range onDisk {
		if !registered[id] {
			t.Errorf("katalog modułu %s nie jest zarejestrowany (brak importu w modules/all/all.go albo inny identyfikator)", id)
		}
	}
}
