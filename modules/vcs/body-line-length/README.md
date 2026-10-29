# vcs.body-line-length

## Reguła
Wiersze ciała komunikatu commita (od wiersza 3) mają najwyżej 72 znaki. Wyjątki: linie stopki
`Co-Authored-By:` i `Signed-off-by:`.

## Źródło
Standard komunikatów commitów Danaco.

## Działanie
Wyzwalacz: `git.commit`. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 3 ustalenia na commit.
