<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# danaco-standards-monitor — standard modułu

## 1. Układ

Każdy moduł jest osobnym pakietem Go w katalogu `modules/<grupa>/<moduł>/`:

| Plik | Zawartość |
|---|---|
| `module.go` | metadane i implementacja; rejestracja w `init()` |
| `module_test.go` | test oparty na przykładach z `testdata/` |
| `testdata/pass/` | co najmniej jeden przykład obiektu zgodnego z regułą |
| `testdata/fail/` | co najmniej jeden przykład naruszenia |
| `README.md` | reguła, uzasadnienie, źródło w standardzie, przykłady, tryb domyślny |
| `data/` | dane reguły (wykazy, wzorce), jeżeli moduł ich używa |

Przykład modułu skanowania opisuje w pliku `<nazwa>.event.json` drzewo katalogów (pola `files`, `dirs`, `links`, `age_hours`, `root`) i dane próbne źródła danych (pole `probe`: `git`, `github`, `open`, `now`; `{{ROOT}}` oznacza katalog obiektu). Przykład w `testdata/` to plik obiektu; opcjonalny plik `<nazwa>.event.json` obok podaje czynność i ścieżkę, pod
którą obiekt ma być oceniany (np. ścieżka ze słowem `.bak`).

## 2. Metadane

| Pole | Wymaganie |
|---|---|
| `ID` | `<grupa>.<moduł>`, małe litery, cyfry i myślniki; unikalny |
| `Title` | jedno zdanie po polsku: co reguła sprawdza |
| `Standard` | odwołanie do źródła reguły (dokument, punkt, decyzja Danaco Official z datą) |
| `Severity` | `info`, `warning`, `error` |
| `DefaultMode` | `observe`, `warn`, `block`; nowa reguła: `observe`, chyba że decyzja Danaco Official stanowi inaczej |
| `Triggers` | czynności i rodzaje obiektów, typy plików albo wzorce ścieżek, przy których moduł się uruchamia |
| `NeedsManifest` | `true`, jeżeli moduł potrzebuje wartości z manifestu (moduł środowiskowy) |

## 3. Zasady implementacji

- Moduł sprawdza jedną regułę. Dwie różne reguły to dwa moduły.
- Moduł nie zawiera wartości zależnych od serwera; pobiera je z kontekstu (manifest).
- Moduł nie uruchamia programów zewnętrznych i nie korzysta z sieci; dane z git, GitHub i procesów pobiera przez `ctx.Probe` (`NeedsProbe: true`), a pliki czyta bezpośrednio.
- Moduł nie zmienia obiektu ani systemu; tylko czyta.
- Komunikat ustalenia jest po polsku, zaczyna się od obiektu, opisuje naruszenie i ma osobne pole z poprawką.
- Czas działania modułu dla jednego obiektu poniżej 5 ms przy treści do 2 MB.

## 4. Kontrola modułów

Test `internal/registry` sprawdza dla każdego zarejestrowanego modułu: poprawność identyfikatora i metadanych,
obecność `README.md`, co najmniej jeden przykład w `testdata/pass/` i `testdata/fail/`, brak ustaleń dla przykładów
poprawnych i co najmniej jedno ustalenie dla każdego przykładu błędnego.
