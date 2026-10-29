# naming.polish-member-filename

## Reguła
Nazwa pliku nie zawiera członu polskiego z wykazu `data/polish-name-members.tsv` (2800 pozycji). Nazwa dzielona
na człony po myślnikach, podkreśleniach, kropkach i zmianie wielkości liter; porównanie bez diakrytyków, małymi
literami.

## Źródło
Standard nazw Danaco; nazwy techniczne po angielsku. Wykaz `polish-name-members.tsv` z `danaco-config` (commit
źródła dołączony w `data/README.md`); słownik pojęć (rozdz. 10) i `rules/rename-map.tsv`.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `error`. Tryb domyślny: `warn`.
