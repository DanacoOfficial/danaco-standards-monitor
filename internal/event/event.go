// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package event defines the dsm.event/1 input model and its validation.
package event

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// Schema is the supported major version of the event schema.
const Schema = "dsm.event/1"

// Action identifies the activity performed on the object.
type Action string

// Supported actions.
const (
	FileWrite      Action = "file.write"
	FileEdit       Action = "file.edit"
	FileDelete     Action = "file.delete"
	ShellCommand   Action = "shell.command"
	GitCommit      Action = "git.commit"
	GitPush        Action = "git.push"
	MessageReply   Action = "message.reply"
	PromptSubmit   Action = "prompt.submit"
	ConfigChange   Action = "config.change"
	PackageInstall Action = "package.install"
	UnitChange     Action = "unit.change"
	ScanPath       Action = "scan.path"
	ScanRemote     Action = "scan.remote"
)

// Actions lists every supported action in a stable order.
var Actions = []Action{
	FileWrite, FileEdit, FileDelete, ShellCommand, GitCommit, GitPush,
	MessageReply, PromptSubmit, ConfigChange, PackageInstall, UnitChange, ScanPath, ScanRemote,
}

// Kind identifies the type of the checked object.
type Kind string

// Supported object kinds.
const (
	KindFile    Kind = "file"
	KindCommand Kind = "command"
	KindMessage Kind = "message"
	KindCommit  Kind = "commit"
	KindPath    Kind = "path"
)

// Role identifies the actor role.
type Role string

// Supported actor roles.
const (
	RoleOfficial Role = "official"
	RoleAgent    Role = "agent"
	RoleSubagent Role = "subagent"
	RoleService  Role = "service"
)

// MaxInlineContent is the content size above which callers send only the path.
const MaxInlineContent = 2 * 1024 * 1024

// Actor describes who performs the action.
type Actor struct {
	Account string `json:"account"`
	Role    Role   `json:"role"`
	Session string `json:"session"`
}

// Object describes the checked object.
type Object struct {
	Kind            Kind    `json:"kind"`
	Path            string  `json:"path,omitempty"`
	Content         *string `json:"content,omitempty"`
	PreviousContent *string `json:"previous_content,omitempty"`
	Command         string  `json:"command,omitempty"`
}

// Context carries information about the calling environment.
type Context struct {
	Cwd     string `json:"cwd,omitempty"`
	Project string `json:"project,omitempty"`
	Tool    string `json:"tool,omitempty"`
	Event   string `json:"event,omitempty"`
}

// Event is a single checked activity.
type Event struct {
	Schema  string  `json:"schema"`
	Action  Action  `json:"action"`
	Actor   Actor   `json:"actor"`
	Object  Object  `json:"object"`
	Context Context `json:"context"`
}

// Read decodes and validates an event; unknown fields are rejected.
func Read(r io.Reader) (*Event, error) {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	var ev Event
	if err := decoder.Decode(&ev); err != nil {
		return nil, fmt.Errorf("nieprawidłowe zdarzenie: %w", err)
	}
	if err := ev.Validate(); err != nil {
		return nil, err
	}
	return &ev, nil
}

// Validate checks schema version, enumerations and path form.
func (e *Event) Validate() error {
	if e.Schema != Schema {
		return fmt.Errorf("nieobsługiwana wersja schematu zdarzenia %q, oczekiwana %q", e.Schema, Schema)
	}
	if !knownAction(e.Action) {
		return fmt.Errorf("nieznana czynność %q", e.Action)
	}
	switch e.Object.Kind {
	case KindFile, KindCommand, KindMessage, KindCommit, KindPath:
	default:
		return fmt.Errorf("nieznany rodzaj obiektu %q", e.Object.Kind)
	}
	switch e.Actor.Role {
	case "", RoleOfficial, RoleAgent, RoleSubagent, RoleService:
	default:
		return fmt.Errorf("nieznana rola %q", e.Actor.Role)
	}
	if e.Object.Path != "" && !filepath.IsAbs(e.Object.Path) {
		return fmt.Errorf("ścieżka obiektu %q nie jest bezwzględna", e.Object.Path)
	}
	if e.Context.Cwd != "" && !filepath.IsAbs(e.Context.Cwd) {
		return fmt.Errorf("katalog roboczy %q nie jest bezwzględny", e.Context.Cwd)
	}
	if (e.Object.Kind == KindFile || e.Object.Kind == KindPath) && e.Object.Path == "" {
		return errors.New("obiekt typu plik albo ścieżka wymaga pola path")
	}
	if e.Object.Kind == KindCommand && strings.TrimSpace(e.Object.Command) == "" {
		return errors.New("obiekt typu polecenie wymaga pola command")
	}
	return nil
}

func knownAction(a Action) bool {
	for _, known := range Actions {
		if a == known {
			return true
		}
	}
	return false
}

// Text returns the inline content or an empty string.
func (o Object) Text() string {
	if o.Content == nil {
		return ""
	}
	return *o.Content
}

// HasContent reports whether content was supplied inline.
func (o Object) HasContent() bool {
	return o.Content != nil
}
