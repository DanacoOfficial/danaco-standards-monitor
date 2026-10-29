# vcs.commit-attribution

## Reguła
Commit tworzony przez agenta (`role=agent` albo `role=subagent`) zawiera linię atrybucji
`Co-Authored-By: Danaco Code CLI <support@danaco-group.pl>` jako jedną z linii komunikatu.
Commity Danaco Official (`role=official`) nie są oceniane.

## Źródło
Wymóg atrybucji commitów tworzonych w Danaco Code CLI.

## Działanie
Wyzwalacz: `git.commit`. Waga: `warning`. Tryb domyślny: `warn`.
