# variables.hardcoded-user-home

## Reguła
Kod nie zawiera ścieżek `/home/` ani `/root/` wpisanych na sztywno. Katalog domowy odczytuje się ze zmiennej
środowiska HOME albo z pola `users` manifestu serwera.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 3 ustalenia
na plik.
