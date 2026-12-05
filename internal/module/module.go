// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package module defines the interface implemented by every control module.
package module

import (
	"fmt"
	"os"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/probe"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// Trigger selects events: every listed action combined with every listed file type; empty FileTypes means any.
type Trigger struct {
	Actions   []event.Action
	FileTypes []classify.FileType
}

type Meta struct {
	ID            string
	Title         string
	Standard      string
	Severity      verdict.Severity
	DefaultMode   verdict.Effect
	Triggers      []Trigger
	NeedsManifest bool
	// NeedsProbe is true for modules that read git, GitHub or process data through Context.Probe.
	NeedsProbe bool
}

// Result is a violation reported by a module before effect resolution.
type Result struct {
	Message string
	Fix     string
	Path    string
	Line    int
}

type Context struct {
	Event    *event.Event
	Info     classify.Info
	Manifest *manifest.Manifest
	// Probe is nil when the caller supplies no data source; modules with NeedsProbe are then skipped.
	Probe   probe.Probe
	content *string
	err     error
}

type Module interface {
	Meta() Meta
	Check(ctx *Context) []Result
}

// MaxReadSize limits the size of files read from disk when content is not supplied inline.
const MaxReadSize = 64 * 1024 * 1024

func NewContext(ev *event.Event, info classify.Info, m *manifest.Manifest) *Context {
	return &Context{Event: ev, Info: info, Manifest: m}
}

// Content returns inline content, otherwise reads the object file once; absent files yield empty content.
func (c *Context) Content() (string, error) {
	if c.content != nil || c.err != nil {
		return deref(c.content), c.err
	}
	if c.Event.Object.HasContent() {
		text := c.Event.Object.Text()
		c.content = &text
		return text, nil
	}
	empty := ""
	if c.Event.Object.Path == "" || c.Event.Action == event.FileDelete {
		c.content = &empty
		return empty, nil
	}
	stat, err := os.Stat(c.Event.Object.Path)
	if err != nil || stat.IsDir() {
		c.content = &empty
		return empty, nil
	}
	if stat.Size() > MaxReadSize {
		c.err = fmt.Errorf("plik %s przekracza %d bajtów", c.Event.Object.Path, MaxReadSize)
		return "", c.err
	}
	data, err := os.ReadFile(c.Event.Object.Path)
	if err != nil {
		c.err = err
		return "", err
	}
	text := string(data)
	c.content = &text
	return text, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*$`)

// ValidateMeta checks the metadata required by docs/module-standard.md.
func ValidateMeta(m Meta) error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("identyfikator modułu %q nie ma postaci <grupa>.<moduł>", m.ID)
	}
	if m.Title == "" || m.Standard == "" {
		return fmt.Errorf("moduł %s: wymagane pola Title i Standard", m.ID)
	}
	switch m.Severity {
	case verdict.Info, verdict.Warning, verdict.Error:
	default:
		return fmt.Errorf("moduł %s: nieznana waga %q", m.ID, m.Severity)
	}
	switch m.DefaultMode {
	case verdict.Observe, verdict.Warn, verdict.Block:
	default:
		return fmt.Errorf("moduł %s: nieznany tryb domyślny %q", m.ID, m.DefaultMode)
	}
	if len(m.Triggers) == 0 {
		return fmt.Errorf("moduł %s: brak wyzwalaczy", m.ID)
	}
	for _, t := range m.Triggers {
		if len(t.Actions) == 0 {
			return fmt.Errorf("moduł %s: wyzwalacz bez czynności", m.ID)
		}
	}
	return nil
}
