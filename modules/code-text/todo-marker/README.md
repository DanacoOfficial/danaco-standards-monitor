<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# code-text.todo-marker

## Reguła
Komentarz w kodzie nie zawiera znacznika niedokończonej pracy: TODO, FIXME, XXX, HACK, WIP, KLUDGE. Komentarze
istniejące w poprzedniej treści (ten sam tekst) są pomijane.

## Źródło
Skill `engineering-discipline`: zakaz śladów pracy w toku; prace do wykonania zapisuje się w planie albo w rejestrze
zadań, nie w komentarzach.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń na plik.
