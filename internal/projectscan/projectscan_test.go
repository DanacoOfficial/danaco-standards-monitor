// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package projectscan

import (
	"os"
	"path/filepath"
	"testing"
)

func build(t *testing.T, dirs ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestGroupAndProjectDetection(t *testing.T) {
	root := build(t, "solo/repository", "many/repositories/a", "grp/a/repository", "grp/b/repositories/x", "grp/danaco-official", "plain/notes")
	cases := map[string][2]bool{
		"solo": {true, false}, "many": {true, false}, "grp": {false, true}, "grp/a": {true, false}, "plain": {false, false}, "grp/danaco-official": {false, false},
	}
	for name, want := range cases {
		path := filepath.Join(root, name)
		if IsProject(path) != want[0] || IsGroup(path) != want[1] {
			t.Errorf("%s: project=%v group=%v, expected %v", name, IsProject(path), IsGroup(path), want)
		}
	}
}

func TestInReference(t *testing.T) {
	root := build(t, "solo/repository", "grp/a/repository", "plain/reference")
	cases := map[string]bool{
		"solo/reference/x.md": true, "solo/repository/reference/x.md": false, "grp/a/reference/x.md": true, "grp/reference/x.md": false,
		"solo/repository/a.go": false, "plain/reference/x.md": true,
	}
	for name, want := range cases {
		if got := InReference(root, filepath.Join(root, name)); got != want {
			t.Errorf("%s: %v, expected %v", name, got, want)
		}
	}
	if InReference(root, filepath.Join(filepath.Dir(root), "outside/reference/x.md")) {
		t.Error("a path outside the projects root is not reference material")
	}
}
