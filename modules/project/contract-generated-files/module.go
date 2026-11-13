// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package contractgeneratedfiles implements project.contract-generated-files.
package contractgeneratedfiles

import (
	"path"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var headerCommentPrefix = regexp.MustCompile(`^[ \t]*(//|#|/\*|\*|<!--|@|')`)

var generatedPhrase = regexp.MustCompile(`(?i)(?:code\s+generated|generated\s+by|auto[-\s]?generated|@generated)`)

var doNotEdit = regexp.MustCompile(`(?i)do\s+not\s+edit`)

const headerBytes = 2048

var documentExtensions = map[string]bool{
	".md": true, ".rst": true, ".txt": true, ".adoc": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "project.contract-generated-files",
		Title:       "Plik oznaczony nagłówkiem „DO NOT EDIT” zmieniany jest wyłącznie przez generator.",
		Standard:    "Źródłem prawdy kontraktów (shared/contract.json → shared/contract.go, client/src/contract.ts) jest generator; ręczna edycja plików wygenerowanych rozstraja Go↔TypeScript.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	prev := ctx.Event.Object.PreviousContent
	if prev == nil {
		return nil
	}
	head := *prev
	if len(head) > headerBytes {
		head = head[:headerBytes]
	}
	if !isGeneratedHeader(head, ctx.Event.Object.Path) {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Event.Object.Path + " zawiera znacznik „DO NOT EDIT”; ręczna edycja albo kasacja łamie synchronizację Go↔TypeScript.",
		Fix:     "Zmień źródło kontraktu (np. shared/contract.json), uruchom generator opisany w manifeście i zapisz wygenerowany plik.",
	}}
}

func isGeneratedHeader(head, filePath string) bool {
	locPhrase := generatedPhrase.FindStringIndex(head)
	if locPhrase == nil {
		return false
	}
	locEdit := doNotEdit.FindStringIndex(head)
	if locEdit == nil {
		return false
	}
	if locEdit[0] <= locPhrase[1] {
		return false
	}
	ext := strings.ToLower(path.Ext(filePath))
	if documentExtensions[ext] {
		return isInHeaderComment(head, locPhrase[0]) && isInHeaderComment(head, locEdit[0])
	}
	return true
}

func isInHeaderComment(text string, offset int) bool {
	start := offset
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	end := offset
	for end < len(text) && text[end] != '\n' {
		end++
	}
	return headerCommentPrefix.MatchString(text[start:end])
}

func init() { registry.Register(rule{}) }
