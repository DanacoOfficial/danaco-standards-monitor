# variables.hardcoded-group

## Reguła
Kod nie zawiera literału nazwy grupy użytkowników z manifestu (`groups`). Przy edycji ustaleniem jest wyłącznie
wzrost liczby wystąpień.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Wymaga manifestu. Waga: `error`. Tryb domyślny: `warn`.
