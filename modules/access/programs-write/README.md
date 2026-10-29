# access.programs-write

## Reguła
Zapis, edycja i usunięcie plików w katalogu programów (`paths.programs` z manifestu) są zarezerwowane dla kont
administracyjnych. Konto agenta (`role=agent` albo `role=subagent`) próbujące pisać w tym katalogu dostaje
blokadę. Konta `official` i `service` są pomijane.

## Źródło
Katalog programów nexusa (tylko do odczytu dla kont agentów); wpisy do rejestru programów prowadzi narzędzie
wdrożenia programu (danaco-programs-index itp.).

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
