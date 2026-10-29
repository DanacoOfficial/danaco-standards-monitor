# naming.technical-name-form

## Reguła
Nazwa pliku składa się z małych liter ASCII, cyfr, myślników, kropek i podkreśleń, bez spacji i polskich znaków.
Wyjątki: nazwy ustalone konwencją narzędzi (`README.md`, `LICENSE`, `Makefile`, `Dockerfile`, `CHANGELOG.md`,
`SKILL.md` i podobne).

## Źródło
Standard nazw Danaco (skill `naming-standards`); kontroler `technical-name-form-check` projektu z 22.10.2026.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `error`. Tryb domyślny: `warn`.
