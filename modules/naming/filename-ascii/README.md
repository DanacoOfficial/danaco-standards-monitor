# naming.filename-ascii

## Reguła
Nazwa pliku zapisana jest wyłącznie znakami ASCII. Znaki diakrytyczne i inne znaki o kodzie powyżej 0x7F są
niedozwolone.

## Źródło
Standard nazw Danaco: nazwy techniczne po angielsku bez diakrytyków.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `error`. Tryb domyślny: `warn`.
