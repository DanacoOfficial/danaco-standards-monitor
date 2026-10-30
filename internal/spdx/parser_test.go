// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package spdx

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		expr    string
		want    []string
		wantErr bool
	}{
		{"MIT", []string{"MIT"}, false},
		{"Apache-2.0", []string{"Apache-2.0"}, false},
		{"Apache-2.0 OR MIT", []string{"Apache-2.0", "MIT"}, false},
		{"MIT AND Apache-2.0", []string{"MIT", "Apache-2.0"}, false},
		{"GPL-3.0-or-later WITH Classpath-exception-2.0", []string{"GPL-3.0-or-later"}, false},
		{"GPL-2.0-only+", []string{"GPL-2.0-only"}, false},
		{"(MIT OR Apache-2.0) AND GPL-3.0-or-later", []string{"MIT", "Apache-2.0", "GPL-3.0-or-later"}, false},
		{"proprietary", []string{"proprietary"}, false},
		{"", nil, true},
		{"MIT AND", nil, true},
		{"MIT OR OR Apache-2.0", nil, true},
		{"(MIT OR Apache-2.0", nil, true},
		{"MIT WITH", nil, true},
	}
	for _, tc := range tests {
		got, err := Parse(tc.expr)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Parse(%q): oczekiwany błąd, got %v", tc.expr, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q): nieoczekiwany błąd %v", tc.expr, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q) = %v, chcę %v", tc.expr, got, tc.want)
		}
	}
}

func TestIsKnown(t *testing.T) {
	for _, id := range []string{"MIT", "Apache-2.0", "GPL-3.0-or-later", "proprietary", "UNLICENSED"} {
		if !IsKnown(id) {
			t.Errorf("IsKnown(%q) = false, chcę true", id)
		}
	}
	for _, id := range []string{"XYZ-999", "Fake-License", "mit"} {
		if IsKnown(id) {
			t.Errorf("IsKnown(%q) = true, chcę false", id)
		}
	}
}
