# naming.polish-member-identifier

## Reguła
Identyfikator w kodzie (funkcja, zmienna, klasa, moduł) nie zawiera członu polskiego z wykazu
`data/polish-name-members.tsv`. Identyfikator dzielony na człony po myślnikach, podkreśleniach i zmianie
wielkości liter; porównanie bez diakrytyków, małymi literami. Przy edycji ustaleniem jest wyłącznie
identyfikator, który nie występował w poprzedniej treści.

## Źródło
Standard nazw Danaco (identyfikatory po angielsku); wykaz `polish-name-members.tsv` z `danaco-config`;
słownik pojęć (rozdz. 10).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 10 ustaleń
na plik.
