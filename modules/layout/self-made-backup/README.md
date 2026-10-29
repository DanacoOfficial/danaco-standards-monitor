# layout.self-made-backup

## Reguła
Agent nie tworzy własnych kopii zapasowych: plików w katalogach `backup/`, `kopia/`, `kopie-zapasowe/`, `snapshot/`
ani archiwów z członem `backup`, `kopia`, `snapshot`.

## Źródło
Decyzja Danaco Official z 29.10.2026 (kopie i `backup/` niedozwolone; kopie wykonuje system kopii serwera, historia
zmian jest w git). Wcześniej: kontroler `self-made-backup-check` projektu z 22.10.2026.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `scan.path`. Waga: `error`. Tryb domyślny: `block`.
