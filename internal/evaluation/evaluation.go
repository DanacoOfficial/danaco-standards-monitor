// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package evaluation runs selected modules for an event and produces the verdict.
package evaluation

import (
	"fmt"
	"strings"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/probe"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type Options struct {
	Enforce bool
	Now     time.Time
	// Probe supplies git, GitHub and process data to modules that need it.
	Probe probe.Probe
}

// ManifestRule identifies findings about the manifest itself.
const ManifestRule = "monitor.manifest"

// ModuleFailureRule identifies findings about a module that failed during execution.
const ModuleFailureRule = "monitor.module-failure"

// Run evaluates the event; manifestErr describes a manifest that was requested but could not be loaded.
func Run(ev *event.Event, man *manifest.Manifest, manifestErr error, opts Options) verdict.Verdict {
	start := time.Now()
	if opts.Now.IsZero() {
		opts.Now = start
	}
	out := verdict.Verdict{Schema: verdict.Schema, Findings: []verdict.Finding{}}
	out.Manifest = manifestState(man, manifestErr)
	if man == nil && opts.Enforce {
		message := "Brak manifestu serwera w punkcie egzekucji; kontrola nie może zostać wykonana."
		if manifestErr != nil {
			message = "Manifest serwera jest niepoprawny w punkcie egzekucji: " + manifestErr.Error()
		}
		out.Findings = append(out.Findings, verdict.Finding{
			Rule: ManifestRule, Severity: verdict.Error, Effect: verdict.Block, Message: message,
			Fix: "Wskaż poprawny manifest parametrem --manifest albo zmienną " + manifest.EnvPath + ".",
		})
	}
	info := classify.Of(ev)
	ctx := module.NewContext(ev, info, man)
	ctx.Probe = opts.Probe
	for _, m := range registry.Select(info) {
		meta := m.Meta()
		if meta.NeedsManifest && man == nil {
			out.Skipped = append(out.Skipped, verdict.Skipped{Rule: meta.ID, Reason: "moduł wymaga manifestu serwera"})
			continue
		}
		if meta.NeedsProbe && opts.Probe == nil {
			out.Skipped = append(out.Skipped, verdict.Skipped{Rule: meta.ID, Reason: "moduł wymaga źródła danych (git, GitHub, procesy); użyj polecenia scan"})
			continue
		}
		effect := meta.DefaultMode
		if override, ok := man.EffectFor(meta.ID); ok {
			effect = override
		}
		if effect == verdict.Off {
			out.Skipped = append(out.Skipped, verdict.Skipped{Rule: meta.ID, Reason: "reguła wyłączona w manifeście"})
			continue
		}
		out.ModulesRun++
		results, failure := runModule(m, ctx)
		if failure != nil {
			out.Findings = append(out.Findings, verdict.Finding{
				Rule: ModuleFailureRule, Severity: verdict.Error, Effect: verdict.Warn,
				Message:  fmt.Sprintf("Moduł %s zakończył się błędem: %v", meta.ID, failure),
				Fix:      "Zgłoś błąd modułu; wynik tej reguły dla obiektu jest nieznany.",
				Location: verdict.Location{Path: ev.Object.Path},
			})
			continue
		}
		for _, r := range results {
			path := r.Path
			if path == "" {
				path = ev.Object.Path
			}
			if man != nil && !strings.HasPrefix(meta.ID, "project.") && projectscan.InReference(man.Paths.Projects, path) {
				out.Skipped = append(out.Skipped, verdict.Skipped{Rule: meta.ID, Reason: "katalog reference/ jest lokalnym materiałem porównawczym poza regułami: " + path})
				continue
			}
			if man.Excepted(meta.ID, path, opts.Now) {
				out.Skipped = append(out.Skipped, verdict.Skipped{Rule: meta.ID, Reason: "wyjątek w manifeście dla " + path})
				continue
			}
			out.Findings = append(out.Findings, verdict.Finding{
				Rule: meta.ID, Severity: meta.Severity, Effect: effect, Message: r.Message, Fix: r.Fix,
				Location: verdict.Location{Path: path, Line: r.Line},
			})
		}
	}
	out.Decision = verdict.Decide(out.Findings)
	out.DurationMS = time.Since(start).Milliseconds()
	return out
}

func runModule(m module.Module, ctx *module.Context) (results []module.Result, failure error) {
	defer func() {
		if r := recover(); r != nil {
			failure = fmt.Errorf("%v", r)
		}
	}()
	if _, err := ctx.Content(); err != nil {
		return nil, err
	}
	return m.Check(ctx), nil
}

func manifestState(man *manifest.Manifest, err error) verdict.ManifestState {
	if man != nil {
		return verdict.ManifestState{Loaded: true, Server: man.Server.Name}
	}
	if err != nil {
		return verdict.ManifestState{Loaded: false, Error: err.Error()}
	}
	return verdict.ManifestState{Loaded: false}
}
