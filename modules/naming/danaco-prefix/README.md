# naming.danaco-prefix

## Reguła
Nazwa pliku jednostki systemd dodanej przez Danaco (z rozszerzeniem `.service`, `.timer`, `.socket`, `.path`,
`.mount` albo `.target`) zaczyna się od `danaco-`. Jednostki serwera spoza Danaco pomija się przez wpis
w `exceptions` manifestu.

## Źródło
Standard nazw Danaco; kontroler `danaco-prefix-check` projektu z 22.10.2026.

## Działanie
Wyzwalacze: `file.write`, `scan.path` dla plików jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
