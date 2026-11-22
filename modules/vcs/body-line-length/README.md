<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.body-line-length

## Reguła
Wiersze ciała komunikatu commita (od wiersza 3) mają najwyżej 72 znaki. Wyjątki: linie stopki
`Co-Authored-By:` i `Signed-off-by:`.

## Źródło
Standard komunikatów commitów Danaco.

## Działanie
Wyzwalacz: `git.commit`. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 3 ustalenia na commit.
