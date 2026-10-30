// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package filenameascii implements naming.filename-ascii.
package filenameascii

import (
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "naming.filename-ascii",
		Title: "Nazwa pliku pochodzi z POSIX portable filename character set.",
		Standard: "IEEE Std 1003.1-2024 § 3.282 Portable Filename Character Set " +
			"(A-Z, a-z, 0-9, kropka, podkreślenie, myślnik; nazwa nie zaczyna się myślnikiem); " +
			"RFC 3986 § 2.3 Unreserved Characters dla kompatybilności z URI.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := ctx.Info.Base
	if name == "" {
		return nil
	}
	for _, r := range name {
		if r > 0x7F {
			return []module.Result{{
				Message: "Nazwa pliku " + name + " zawiera znak spoza ASCII (U+" + hex4(uint32(r)) + ").",
				Fix:     "Zastąp znaki diakrytyczne odpowiednikami ASCII; nazwy techniczne są po angielsku.",
			}}
		}
		if r < 0x20 || r == 0x7F {
			return []module.Result{{
				Message: "Nazwa pliku " + name + " zawiera znak sterujący ASCII (U+" + hex4(uint32(r)) + ").",
				Fix:     "Usuń znaki sterujące (nowe linie, tabulatory, DEL) z nazwy pliku.",
			}}
		}
		if !isPortable(r) {
			return []module.Result{{
				Message: "Nazwa pliku " + name + " zawiera znak `" + string(r) + "` spoza POSIX portable filename character set.",
				Fix:     "Użyj wyłącznie liter A-Z, a-z, cyfr 0-9, kropki, podkreślenia lub myślnika.",
			}}
		}
	}
	if name[0] == '-' {
		return []module.Result{{
			Message: "Nazwa pliku " + name + " zaczyna się myślnikiem.",
			Fix:     "Nazwa nie zaczyna się myślnikiem (konflikt z argumentem programu POSIX); zmień nazwę albo poprzedź `./` w poleceniu.",
		}}
	}
	return nil
}

func isPortable(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
		(r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-'
}

func hex4(v uint32) string {
	const digits = "0123456789ABCDEF"
	b := make([]byte, 4)
	for i := 3; i >= 0; i-- {
		b[i] = digits[v&0xF]
		v >>= 4
	}
	return string(b)
}

func init() { registry.Register(rule{}) }
