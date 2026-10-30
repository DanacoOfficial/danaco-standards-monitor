// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

//go:build ignore

// Program gen-spdx pobiera SPDX License List z spdx.org i wygenerowuje
// internal/spdx/licenses.go z aktualną listą identyfikatorów.
//
// Uruchomienie:  go run scripts/gen-spdx.go [-output internal/spdx/licenses.go]
//
// Wymaga dostępu do sieci. Normalny build i test monitora NIE wywołują
// tego programu — build tag `ignore` wyklucza go z `go build ./...`.
// Lista identyfikatorów commitowana jest w drzewie i wystarcza do pracy
// offline.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

const defaultURL = "https://spdx.org/licenses/licenses.json"

type licenseList struct {
	LicenseListVersion string    `json:"licenseListVersion"`
	Licenses           []license `json:"licenses"`
}

type license struct {
	LicenseID       string `json:"licenseId"`
	IsDeprecated    bool   `json:"isDeprecatedLicenseId"`
	ReferenceNumber int    `json:"referenceNumber"`
}

// danacoReserved to identyfikatory spoza SPDX License List, uznawane przez
// Danaco za prawidłowe (np. kod zamknięty bez licencji otwartej).
var danacoReserved = []string{"proprietary", "UNLICENSED"}

func main() {
	output := flag.String("output", "internal/spdx/licenses.go", "ścieżka pliku wyjściowego")
	url := flag.String("url", defaultURL, "adres JSON SPDX License List")
	includeDeprecated := flag.Bool("include-deprecated", false, "czy dołączać identyfikatory oznaczone jako deprecated")
	flag.Parse()

	data, err := fetch(*url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pobranie listy SPDX nie powiodło się:", err)
		os.Exit(1)
	}
	var list licenseList
	if err := json.Unmarshal(data, &list); err != nil {
		fmt.Fprintln(os.Stderr, "parsowanie JSON SPDX nie powiodło się:", err)
		os.Exit(1)
	}
	ids := collect(list, *includeDeprecated)
	if err := write(*output, list.LicenseListVersion, ids); err != nil {
		fmt.Fprintln(os.Stderr, "zapis pliku nie powiódł się:", err)
		os.Exit(1)
	}
	fmt.Printf("Wygenerowano %s (%d identyfikatorów, SPDX License List %s)\n",
		*output, len(ids), list.LicenseListVersion)
}

func fetch(url string) ([]byte, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func collect(list licenseList, includeDeprecated bool) []string {
	seen := map[string]bool{}
	for _, l := range list.Licenses {
		if !includeDeprecated && l.IsDeprecated {
			continue
		}
		seen[l.LicenseID] = true
	}
	for _, id := range danacoReserved {
		seen[id] = true
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func write(path, version string, ids []string) error {
	var b strings.Builder
	b.WriteString("// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.\n")
	b.WriteString("// SPDX-License-Identifier: proprietary\n\n")
	b.WriteString("// Package spdx holds the SPDX License List for identifier validation.\n")
	b.WriteString("// Wygenerowane przez scripts/gen-spdx.go — nie edytuj ręcznie.\n")
	b.WriteString("package spdx\n\n")
	b.WriteString("const ListVersion = \"")
	b.WriteString(version)
	b.WriteString("\"\n\n")
	b.WriteString("var known = map[string]bool{\n")
	for _, id := range ids {
		b.WriteString("\t\"")
		b.WriteString(id)
		b.WriteString("\": true,\n")
	}
	b.WriteString("}\n\n")
	b.WriteString("func IsKnown(id string) bool { return known[id] }\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
