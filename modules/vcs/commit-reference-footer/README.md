# vcs.commit-reference-footer

## Reguła
Commit typu `feat` albo `fix` ma w komunikacie footer z odwołaniem do zadania: `Refs: <id>`, `Closes: <id>`,
`Fixes: <id>` albo `Related: <id>`.

## Źródło
Standard commitów Danaco.

## Działanie
Wyzwalacz: `git.commit`. Waga: `warning`. Tryb domyślny: `warn`.
