# lifecycle.cache-content

## Reguła
Zapis plików w katalogu pamięci podręcznej (`paths.cache` z manifestu) odbywa się wyłącznie w podkatalogu konta
`accounts/<konto>/`. Pliki poza tą strukturą należą do porządkowania.

## Źródło
Zasada katalogu pamięci podręcznej Danaco: pliki pamięci podręcznej należą do konta i leżą w jego podkatalogu.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Wymaga manifestu. Waga: `warning`. Tryb domyślny: `warn`.
