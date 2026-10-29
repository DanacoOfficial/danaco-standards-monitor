# vcs.commit-message-form

## Reguła
Pierwsza linia komunikatu commita ma formę Conventional Commits 1.0.0 (`<typ>(<zakres>): <opis>`), bez kropki na końcu
i do 72 znaków. Typy dopuszczone: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.
Commity scalenia (`Merge …`) i cofnięcia (`Revert …`) są pomijane.

## Źródło
Conventional Commits 1.0.0; standard commitów Danaco (dziennik zmian prowadzi git-cliff).

## Działanie
Wyzwalacz: `git.commit` (program sam wykrywa `git commit -m …` w `shell.command`). Waga: `error`. Tryb domyślny: `warn`.
