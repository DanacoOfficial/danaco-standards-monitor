# lifecycle.trash-write

## Reguła
Zapis w katalogu kosza (`paths.trash` z manifestu) przez agenta (`role=agent` albo `role=subagent`) jest
zablokowany. Konta `official` i `service` są pomijane (narzędzie kosza i usługa opróżniania kosza).

## Źródło
Zasada kosza Danaco: katalog kosza zasila wyłącznie narzędzie kosza; pliki trafiają tam przez `rm`.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
