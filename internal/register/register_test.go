// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package register

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

func sampleEvent() *event.Event {
	return &event.Event{
		Schema: event.Schema,
		Action: event.FileWrite,
		Actor:  event.Actor{Account: "attacker-not-trusted", Role: event.RoleAgent},
		Object: event.Object{Kind: event.KindFile, Path: "/danaco-nexus/x"},
	}
}

func sampleVerdict(findings int) verdict.Verdict {
	v := verdict.Verdict{Decision: verdict.BlockDown, Manifest: verdict.ManifestState{Server: "danaco-nexus"}}
	for i := 0; i < findings; i++ {
		v.Findings = append(v.Findings, verdict.Finding{Rule: "r.x", Severity: verdict.Warning, Message: "x"})
	}
	return v
}

func currentUsername(t *testing.T) string {
	t.Helper()
	u, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		t.Fatalf("LookupId: %v", err)
	}
	return u.Username
}

func TestAppend_EmptyDir(t *testing.T) {
	if err := Append("", sampleEvent(), sampleVerdict(1), time.Now()); err != nil {
		t.Fatalf("empty dir powinien kończyć się nil, mamy: %v", err)
	}
}

func TestAppend_NoFindings(t *testing.T) {
	dir := t.TempDir()
	if err := Append(dir, sampleEvent(), sampleVerdict(0), time.Now()); err != nil {
		t.Fatalf("brak naruszeń powinien kończyć się nil, mamy: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("katalog nie powinien zawierać plików, zawiera: %v", entries)
	}
}

func TestAppend_WritesFileForUIDAccount(t *testing.T) {
	dir := t.TempDir()
	username := currentUsername(t)
	if err := Append(dir, sampleEvent(), sampleVerdict(1), time.Now()); err != nil {
		t.Fatalf("Append: %v", err)
	}
	want := filepath.Join(dir, "violations."+username+".jsonl")
	data, err := os.ReadFile(want)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", want, err)
	}
	line := strings.TrimRight(string(data), "\n")
	var entry Entry
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("Unmarshal: %v, treść: %q", err, line)
	}
	if entry.Account != username {
		t.Errorf("Entry.Account = %q, chcę %q", entry.Account, username)
	}
	if entry.Actor.Account == entry.Account {
		t.Errorf("Entry.Actor.Account (%q) nie powinno być równe Entry.Account (%q) — konto musi pochodzić z UID procesu, nie z pola zdarzenia", entry.Actor.Account, entry.Account)
	}
}

func TestAppend_AppendsToSameFile(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 3; i++ {
		if err := Append(dir, sampleEvent(), sampleVerdict(1), time.Now()); err != nil {
			t.Fatalf("Append %d: %v", i, err)
		}
	}
	username := currentUsername(t)
	data, err := os.ReadFile(filepath.Join(dir, "violations."+username+".jsonl"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 3 {
		t.Errorf("plik powinien mieć 3 wiersze, ma %d: %q", len(lines), lines)
	}
}

func TestAppend_Disabled(t *testing.T) {
	t.Setenv(EnvDisabled, "1")
	dir := t.TempDir()
	if err := Append(dir, sampleEvent(), sampleVerdict(1), time.Now()); err != nil {
		t.Fatalf("Append: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("DISABLED=1 nie powinno pisać; mamy: %v", entries)
	}
}

func TestDisabled_Values(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"", false},
		{"0", false},
		{"false", false},
		{"no", false},
		{"off", false},
		{"1", true},
		{"true", true},
		{"True", true},
		{"TRUE", true},
		{"yes", true},
		{"on", true},
		{" 1 ", true},
	}
	for _, c := range cases {
		t.Setenv(EnvDisabled, c.value)
		if got := Disabled(); got != c.want {
			t.Errorf("Disabled() z %q = %v, chcę %v", c.value, got, c.want)
		}
	}
}
