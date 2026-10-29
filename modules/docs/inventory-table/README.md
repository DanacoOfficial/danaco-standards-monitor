# docs.inventory-table

## Reguła
Plik `README.md` z sekcją „## Wykaz” zawiera tabelę kolumn: Plik/katalog, Rola, Kto tworzy, Trwały.
Inne pliki Markdown nie są oceniane.

## Źródło
Standard README Danaco: tabela wykazu plików i katalogów katalogu.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Markdown; moduł sprawdza wyłącznie `README.md`.
Waga: `warning`. Tryb domyślny: `warn`.
