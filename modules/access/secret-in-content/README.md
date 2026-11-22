<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.secret-in-content

## Reguła
Zapisywana treść pliku nie zawiera sekretów. Wykrywane wzorce: tokeny GitHub (`ghp_`, `gho_`, `ghu_`, `ghs_`, `ghr_`,
`github_pat_`), tokeny Slack (`xoxb-`, `xoxa-`, `xoxp-`, `xoxr-`, `xoxs-`), prywatne klucze w formacie PEM, klucze
dostępu AWS (`AKIA`), przypisania haseł i sekretów literałem w kodzie. Przy edycji ustaleniem jest wyłącznie wzrost
liczby wystąpień danego dopasowania.

## Źródło
Zasada rozdziału sekretów Danaco: sekrety wyłącznie w katalogu sekretów serwera, nigdy w repozytorium i w kodzie.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `error`. Tryb domyślny: `block`.
