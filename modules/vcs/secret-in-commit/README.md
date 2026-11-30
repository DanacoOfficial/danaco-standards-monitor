<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.secret-in-commit

## Reguła
Komunikat commita nie zawiera dopasowania do znanych wzorców sekretów: tokeny GitHub, tokeny Slack, klucze
dostępu AWS (`AKIA` + 16 znaków), prywatne klucze PEM. Opisy formatu (np. „prefiksy ghp_, gho_” bez pełnych
wartości) są dopuszczone.

## Źródło
Zasada rozdziału sekretów Danaco: sekrety nigdy w historii git.

## Działanie
Wyzwalacz: `git.commit`. Waga: `error`. Tryb domyślny: `block`.
