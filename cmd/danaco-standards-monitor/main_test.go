// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

func runCheck(t *testing.T, input string, args ...string) (int, verdict.Verdict) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"check", "--event", "-"}, args...), strings.NewReader(input), &stdout, &stderr)
	var v verdict.Verdict
	if stdout.Len() > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &v); err != nil {
			t.Fatalf("wyjście nie jest werdyktem: %v: %s", err, stdout.String())
		}
	}
	return code, v
}

func TestCheckExitCodes(t *testing.T) {
	t.Setenv("DANACO_STANDARDS_MONITOR_MANIFEST", "")
	clean := `{"schema":"dsm.event/1","action":"file.write","object":{"kind":"file","path":"/srv/example/projects/demo/notes.md","content":"Treść.\n"}}`
	if code, v := runCheck(t, clean); code != 0 || v.Decision != verdict.Allow || v.Schema != verdict.Schema {
		t.Errorf("czysty plik: kod %d, %+v", code, v)
	}
	protectedWrite := `{"schema":"dsm.event/1","action":"file.write","actor":{"account":"example-agent","role":"agent"},"object":{"kind":"file","path":"/etc/environment","content":"x"}}`
	if code, v := runCheck(t, protectedWrite); code != 2 || v.Decision != verdict.BlockDown {
		t.Errorf("zapis /etc/environment przez agenta: kod %d, %+v", code, v)
	}
	if code, _ := runCheck(t, `{"schema":"dsm.event/9"}`); code != verdict.ExitError {
		t.Errorf("niepoprawne zdarzenie: kod %d", code)
	}
	if code, v := runCheck(t, clean, "--enforce"); code != verdict.ExitError || v.Decision != verdict.BlockDown {
		t.Errorf("--enforce bez manifestu: kod %d, %+v", code, v)
	}
	manifestPath, _ := filepath.Abs("../../examples/manifest.example.json")
	if code, v := runCheck(t, clean, "--manifest", manifestPath, "--enforce"); code != 0 || !v.Manifest.Loaded {
		t.Errorf("--enforce z manifestem: kod %d, %+v", code, v)
	}
}

func TestModeOff(t *testing.T) {
	t.Setenv("DANACO_STANDARDS_MONITOR_MANIFEST", "")
	t.Setenv(EnvMode, "off")
	bad := `{"schema":"dsm.event/1","action":"file.write","actor":{"account":"example-agent","role":"agent"},"object":{"kind":"file","path":"/etc/environment","content":"x"}}`
	code, v := runCheck(t, bad)
	if code != 0 {
		t.Errorf("MODE=off powinien zawsze dawać kod 0, mamy %d", code)
	}
	if v.Decision != verdict.Allow {
		t.Errorf("MODE=off: decision = %q, chcę %q", v.Decision, verdict.Allow)
	}
	if len(v.Findings) != 0 {
		t.Errorf("MODE=off: findings powinny być puste, są: %v", v.Findings)
	}
}

func TestModeObserve(t *testing.T) {
	t.Setenv("DANACO_STANDARDS_MONITOR_MANIFEST", "")
	t.Setenv(EnvMode, "observe")
	bad := `{"schema":"dsm.event/1","action":"file.write","actor":{"account":"example-agent","role":"agent"},"object":{"kind":"file","path":"/etc/environment","content":"x"}}`
	code, _ := runCheck(t, bad, "--enforce")
	if code != 2 {
		t.Errorf("MODE=observe wymusza --enforce=false; kod powinien być 2 (warn), mamy %d", code)
	}
}

func TestModeEnforce(t *testing.T) {
	t.Setenv("DANACO_STANDARDS_MONITOR_MANIFEST", "")
	t.Setenv(EnvMode, "enforce")
	clean := `{"schema":"dsm.event/1","action":"file.write","object":{"kind":"file","path":"/srv/example/projects/demo/notes.md","content":"x"}}`
	code, _ := runCheck(t, clean)
	if code != verdict.ExitError {
		t.Errorf("MODE=enforce bez manifestu: kod %d, chcę %d", code, verdict.ExitError)
	}
}

func TestManifestCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	manifestPath, _ := filepath.Abs("../../examples/manifest.example.json")
	if code := run([]string{"manifest", "validate", manifestPath}, nil, &stdout, &stderr); code != 0 {
		t.Errorf("validate: kod %d: %s", code, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"manifest", "schema"}, nil, &stdout, &stderr); code != 0 || !json.Valid(stdout.Bytes()) {
		t.Errorf("schema: kod %d", code)
	}
	stdout.Reset()
	if code := run([]string{"modules", "--json"}, nil, &stdout, &stderr); code != 0 || !json.Valid(stdout.Bytes()) {
		t.Errorf("modules: kod %d", code)
	}
}
