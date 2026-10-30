// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package transientunit implements runtime.transient-unit-check.
package transientunit

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	transientSuffix = regexp.MustCompile(`\.(service|timer|path|socket|target|mount|scope|slice)$`)
	transientPrefix = regexp.MustCompile(`^(run-|danaco-proba-|systemd-run-)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "runtime.transient-unit",
		Title: "Jednostka systemd w /run/systemd/system/ jest przejściowa; po pracy do wygaszenia.",
		Standard: "systemd.unit(5) rozdział Transient Units; systemd-run(1). " +
			"Jednostki trwałe w /etc/systemd/system/, przejściowe w /run/systemd/system/.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath, event.UnitChange}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if !strings.HasPrefix(path, "/run/systemd/system/") {
		return nil
	}
	base := filepath.Base(path)
	if !transientSuffix.MatchString(base) {
		return nil
	}
	if !transientPrefix.MatchString(base) {
		return nil
	}
	return []module.Result{{
		Message: "Pojawiła się jednostka przejściowa `" + base + "` w /run/systemd/system/.",
		Fix:     "Jednostki trwałe trzymaj w /etc/systemd/system/; przejściowe wygaś po pracy przez `systemctl stop " + base + "` lub pozwól zniknąć po restarcie.",
	}}
}

func init() { registry.Register(rule{}) }
