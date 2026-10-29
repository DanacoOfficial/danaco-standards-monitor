# layout.copy-beside-original

## Reguła
Plik nie może być kopią zostawioną obok oryginału: przyrostki `.bak`, `.old`, `.orig`, `.save`, `.swp`, `.tmp`,
`~`, `.~N~`, człony `.bak-…`, `.pre-…` oraz końcówki nazwy `-kopia`, `-copy`, `-backup`, `-stary`, `-old`, `-new`,
`-final`, `-vN`.

## Źródło
Decyzja Danaco Official z 29.10.2026: kopie, pliki `.bak` i katalogi `backup/` obok plików są niedozwolone;
poprzednie wersje są w historii git. Wcześniej: kontroler `copy-beside-original-check` projektu z 22.10.2026.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `scan.path`. Waga: `error`. Tryb domyślny: `block`.

## Przykłady
- Poprawne: `testdata/pass/` (dokument, kod usługi).
- Błędne: `testdata/fail/` (`router.py.bak`, `programs_hook.py.bak-pre-v2b-2026-10-28`, `README-kopia.md`,
  `.pins.json.pre-english`).
