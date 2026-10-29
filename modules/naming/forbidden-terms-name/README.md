# naming.forbidden-terms-name

## Reguła
Człony nazwy pliku (podział na myślnikach, podkreśleniach, kropkach i zmianie wielkości liter) nie zawierają
określenia zakazanego o zasięgu `name` albo `any`. Człon musi być równy określeniu (człon `engineering` nie jest
członem `engine`).

## Źródło
Wykaz określeń zakazanych `data/forbidden-terms.tsv` (słownik pojęć, rozdz. 11).

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
