// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package register appends verdicts to the violation register named in the manifest.
package register

import (
	"encoding/json"
	"os"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// Entry is one JSON Lines record; object content is never stored.
type Entry struct {
	Time     string            `json:"time"`
	Server   string            `json:"server,omitempty"`
	Action   event.Action      `json:"action"`
	Path     string            `json:"path,omitempty"`
	Command  string            `json:"command,omitempty"`
	Actor    event.Actor       `json:"actor"`
	Event    string            `json:"event,omitempty"`
	Decision verdict.Decision  `json:"decision"`
	Findings []verdict.Finding `json:"findings"`
}

// Append writes the verdict when it contains findings; an empty path disables the register.
func Append(path string, ev *event.Event, v verdict.Verdict, now time.Time) error {
	if path == "" || len(v.Findings) == 0 {
		return nil
	}
	entry := Entry{
		Time: now.UTC().Format(time.RFC3339), Server: v.Manifest.Server, Action: ev.Action, Path: ev.Object.Path,
		Command: ev.Object.Command, Actor: ev.Actor, Event: ev.Context.Event, Decision: v.Decision, Findings: v.Findings,
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(append(line, '\n'))
	return err
}
