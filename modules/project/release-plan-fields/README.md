# project.release-plan-fields

Zgłasza plik `environments/<etap>/plan.json` bez wymaganych pól planu wdrożenia Danaco.

Wymagane pola:
- `version` — semantyczna wersja planu.
- `stages` — lista obiektów etapów.
- `rollback_strategy` — identyfikator strategii cofnięcia.
- `artifacts` — lista artefaktów (z SHA-256 i źródłem).

Tryb domyślny: `warn`.
