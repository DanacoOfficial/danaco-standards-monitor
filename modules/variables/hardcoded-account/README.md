# variables.hardcoded-account

## Reguła
Kod nie zawiera literału nazwy konta serwera (z manifestu `accounts`), poza kontami o roli `official`. Przy edycji
ustaleniem jest wyłącznie wzrost liczby wystąpień.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Wymaga manifestu. Waga: `error`. Tryb domyślny: `warn`.
