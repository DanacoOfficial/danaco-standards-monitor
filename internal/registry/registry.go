// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package registry holds registered modules and the trigger index used to select them.
package registry

import (
	"fmt"
	"sort"
	"sync"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
)

type key struct {
	action   event.Action
	fileType classify.FileType
}

var (
	mu      sync.Mutex
	modules = map[string]module.Module{}
	once    sync.Once
	index   map[key][]module.Module
	sorted  []module.Module
)

// Register adds a module; invalid metadata, duplicates and registration after indexing are programming errors.
func Register(m module.Module) {
	mu.Lock()
	defer mu.Unlock()
	if index != nil {
		panic("registry: rejestracja po zbudowaniu indeksu")
	}
	meta := m.Meta()
	if err := module.ValidateMeta(meta); err != nil {
		panic(err)
	}
	if _, exists := modules[meta.ID]; exists {
		panic(fmt.Sprintf("registry: powtórzony identyfikator modułu %s", meta.ID))
	}
	modules[meta.ID] = m
}

func build() {
	mu.Lock()
	defer mu.Unlock()
	index = map[key][]module.Module{}
	for _, m := range modules {
		sorted = append(sorted, m)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Meta().ID < sorted[j].Meta().ID })
	for _, m := range sorted {
		for _, t := range m.Meta().Triggers {
			types := t.FileTypes
			if len(types) == 0 {
				types = []classify.FileType{classify.Any}
			}
			for _, a := range t.Actions {
				for _, ft := range types {
					index[key{a, ft}] = append(index[key{a, ft}], m)
				}
			}
		}
	}
}

// All returns every module ordered by identifier.
func All() []module.Module {
	once.Do(build)
	return sorted
}

// Select returns the modules triggered by the classified event, without duplicates, ordered by identifier.
func Select(info classify.Info) []module.Module {
	once.Do(build)
	seen := map[string]bool{}
	var selected []module.Module
	for _, a := range info.Actions {
		for _, ft := range []classify.FileType{info.FileType, classify.Any} {
			for _, m := range index[key{a, ft}] {
				id := m.Meta().ID
				if !seen[id] {
					seen[id] = true
					selected = append(selected, m)
				}
			}
		}
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].Meta().ID < selected[j].Meta().ID })
	return selected
}
