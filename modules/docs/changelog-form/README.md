# docs.changelog-form

## Reguła
Plik `CHANGELOG.md` zawiera co najmniej jedną pozycję w formacie Keep a Changelog: nagłówek drugiego poziomu
`## [MAJOR.MINOR.PATCH] - RRRR-MM-DD` albo `## [Unreleased]` (polski synonim `[Niezwolnione]` dopuszczony).

## Źródło
Keep a Changelog 1.1.0; standard dziennika zmian Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Markdown; moduł sprawdza wyłącznie plik o nazwie `CHANGELOG.md`.
Waga: `warning`. Tryb domyślny: `warn`.
