# access.unauthorized-write

## Reguła
Agent (`role=agent` albo `role=subagent`) zapisuje plik wyłącznie w miejscach wskazanych manifestem:
`write_zones.project_roots` (katalogi projektów), `paths.config_repo` (repozytorium konfiguracji),
`write_zones.session_work` (wzorzec katalogu pracy sesji; `*` to jeden poziom nazwy) i `write_zones.temporary`.
Konta `official` i `service` są pomijane.

## Źródło
Zasada miejsc zapisu Danaco; raport inwentaryzacji monitoringu z 29.10.2026 (sekcja wzorców środowiskowych).

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
