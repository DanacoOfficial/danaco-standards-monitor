# project.release-directory-form

## Reguła
Pierwszy segment ścieżki po `/releases/` ma formę `RRRR-MM-DD-MAJOR.MINOR.PATCH[-sufiks]` (np. `2026-10-29-1.0.0`
albo `2026-10-29-1.0.0-rc1`).

## Źródło
Standard projektów Danaco: wydania w `environments/<etap>/releases/<data>-<wersja>`.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
