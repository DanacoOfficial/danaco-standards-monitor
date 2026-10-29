# project.environments-structure

## Reguła
Pierwszy segment ścieżki po `/environments/` należy do listy: `staging` (próba), `production` (produkcja),
`rollback` (rejestr cofnięć), `previews` (podgląd).

## Źródło
Standard projektów Danaco.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
