// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package manifest

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

func example(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../examples/manifest.example.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParseExample(t *testing.T) {
	m, err := Parse(example(t))
	if err != nil {
		t.Fatalf("przykład manifestu: %v", err)
	}
	if m.Server.Name == "" || len(m.AllRoots()) < 2 {
		t.Fatalf("niepełny przykład manifestu: %+v", m.Server)
	}
}

func TestParseRejects(t *testing.T) {
	base := string(example(t))
	cases := map[string]string{
		"nieznane pole":    strings.Replace(base, `"schema"`, `"extra": 1, "schema"`, 1),
		"zła wersja":       strings.Replace(base, `dsm.manifest/1`, `dsm.manifest/2`, 1),
		"ścieżka względna": strings.Replace(base, `"/srv/example/trash"`, `"srv/example/trash"`, 1),
		"zły tryb reguły":  strings.Replace(base, `"rules": {`, `"rules": {"layout.*": "stop", `, 1),
	}
	for name, input := range cases {
		if _, err := Parse([]byte(input)); err == nil {
			t.Errorf("%s: manifest powinien zostać odrzucony", name)
		}
	}
}

func TestEffectForAndExceptions(t *testing.T) {
	m := &Manifest{
		Rules: map[string]verdict.Effect{"layout.*": verdict.Observe, "layout.copy-beside-original": verdict.Block},
		Exceptions: []Exception{
			{Rule: "naming.technical-name-form", PathGlob: "/srv/example/legacy/**", Reason: "dawne pliki", Until: "2026-12-31"},
		},
	}
	if e, _ := m.EffectFor("layout.copy-beside-original"); e != verdict.Block {
		t.Errorf("reguła dokładna: %q", e)
	}
	if e, _ := m.EffectFor("layout.self-made-backup"); e != verdict.Observe {
		t.Errorf("reguła grupy: %q", e)
	}
	if _, ok := m.EffectFor("naming.technical-name-form"); ok {
		t.Error("brak nadpisania nie może zwracać trybu")
	}
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if !m.Excepted("naming.technical-name-form", "/srv/example/legacy/a/Old.md", day) {
		t.Error("wyjątek w okresie obowiązywania nie zadziałał")
	}
	if m.Excepted("naming.technical-name-form", "/srv/example/legacy/a/Old.md", day.AddDate(1, 0, 0)) {
		t.Error("wyjątek po dacie końca nadal działa")
	}
}
