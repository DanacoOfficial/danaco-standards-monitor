# naming.forbidden-terms-identifier

## Reguła
Identyfikator w kodzie (funkcja, zmienna, klasa, moduł) nie zawiera członu z określeniem zakazanym w nazwach.
Identyfikator jest dzielony na człony po myślnikach, podkreśleniach i zmianie wielkości liter; porównanie bez
rozróżniania wielkości. Przy edycji ustaleniem jest wyłącznie identyfikator, który nie występował w poprzedniej
treści.

## Źródło
Wykaz określeń zakazanych `data/forbidden-terms.tsv` (słownik pojęć, rozdz. 11).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 10 ustaleń
na plik.
