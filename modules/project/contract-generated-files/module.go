// Package contractgeneratedfiles implements project.contract-generated-files.
package contractgeneratedfiles

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var generatedMarker = regexp.MustCompile(`(?i)(?:code\s+generated|generated\s+by|auto[-\s]?generated)[^\n]{0,200}do\s+not\s+edit`)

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
	if len(head) > 2048 {
		head = head[:2048]
	}
	if !generatedMarker.MatchString(head) {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Event.Object.Path + " niesie znacznik „DO NOT EDIT”; ręczna edycja albo kasacja łamie synchronizację Go↔TypeScript.",
		Fix:     "Zmień źródło kontraktu (np. shared/contract.json), uruchom generator opisany w manifeście, przekaż wygenerowany plik.",
	}}
}

func init() { registry.Register(rule{}) }
