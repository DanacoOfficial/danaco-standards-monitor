<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.commit-attribution

## Reguła
Commit tworzony przez agenta (`role=agent` albo `role=subagent`) zawiera linię atrybucji
`Co-Authored-By: Danaco Code CLI <support@danaco-group.pl>` jako jedną z linii komunikatu.
Commity Danaco Official (`role=official`) nie są oceniane.

## Źródło
Wymóg atrybucji commitów tworzonych w Danaco Code CLI.

## Działanie
Wyzwalacz: `git.commit`. Waga: `warning`. Tryb domyślny: `warn`.
