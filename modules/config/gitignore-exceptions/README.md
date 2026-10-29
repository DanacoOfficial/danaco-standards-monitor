# config.gitignore-exceptions

## Reguła
Plik `.gitignore` nie zawiera wyjątków (`!<wzorzec>`) dla plików z nazwą wskazującą na sekret (`secret`, `password`,
`haslo`, `token`, `private`, `key`, `credential`, `credentials`).

## Źródło
Zasada rozdziału sekretów Danaco: wyjątek dla pliku sekretu wprowadziłby plik do historii git.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `error`. Tryb domyślny: `block`. Najwyżej 5 ustaleń na plik.
