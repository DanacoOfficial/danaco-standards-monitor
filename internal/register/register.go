// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package register appends verdicts to the violation register.
package register

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const EnvDisabled = "DANACO_STANDARDS_MONITOR_REGISTER_DISABLED"

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

type Entry struct {
	Time     string            `json:"time"`
	Server   string            `json:"server,omitempty"`
	Account  string            `json:"account"`
	Action   event.Action      `json:"action"`
	Path     string            `json:"path,omitempty"`
	Command  string            `json:"command,omitempty"`
	Actor    event.Actor       `json:"actor"`
	Event    string            `json:"event,omitempty"`
	Decision verdict.Decision  `json:"decision"`
	Findings []verdict.Finding `json:"findings"`
}

// Append writes the verdict as a line in violations.<account>.jsonl inside dir.
// Account comes from os.Getuid+user.LookupId, not from ev.Actor.Account.
func Append(dir string, ev *event.Event, v verdict.Verdict, now time.Time) error {
	if dir == "" || len(v.Findings) == 0 {
		return nil
	}
	if Disabled() {
		return nil
	}
	account, err := currentAccount()
	if err != nil {
		return fmt.Errorf("rejestr: nie można wyznaczyć konta procesu: %w", err)
	}
	if !validName.MatchString(account) {
		return fmt.Errorf("rejestr: nazwa konta %q nie spełnia wzorca [a-z0-9-]+", account)
	}
	entry := Entry{
		Time: now.UTC().Format(time.RFC3339), Server: v.Manifest.Server, Account: account,
		Action: ev.Action, Path: ev.Object.Path, Command: ev.Object.Command, Actor: ev.Actor,
		Event: ev.Context.Event, Decision: v.Decision, Findings: v.Findings,
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "violations."+account+".jsonl")
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("rejestr: blokada fcntl nieudana: %w", err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_, err = f.Write(append(line, '\n'))
	return err
}

func Disabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(EnvDisabled))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func currentAccount() (string, error) {
	u, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return "", err
	}
	return u.Username, nil
}
