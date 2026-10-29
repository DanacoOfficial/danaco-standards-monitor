# config.json-form

## Reguła
Plik `.json` ma poprawną postać syntaktyczną. Plik `.jsonl` ma w każdym niepustym wierszu samodzielny poprawny
dokument JSON. Pusty plik jest dopuszczony.

## Źródło
Standard plików konfiguracyjnych Danaco: pliki JSON są odczytywane bezpośrednio przez narzędzia wdrożenia
i konfiguracji; niepoprawny JSON blokuje odczyt.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików JSON. Waga: `error`. Tryb domyślny: `block`.
