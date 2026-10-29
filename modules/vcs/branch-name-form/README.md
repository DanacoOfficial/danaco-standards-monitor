# vcs.branch-name-form

Zgłasza nazwę nowej gałęzi git, która nie trzyma formy `typ/slug`. Rozpoznaje polecenia `git checkout -b`, `git switch -c`, `git branch`.

Dopuszczone typy: `feat`, `fix`, `docs`, `chore`, `refactor`, `perf`, `test`, `ci`, `build`, `release`, `hotfix`, `revert`.

Slug z liter ASCII, cyfr i znaków `.`, `_`, `-`, zaczynający się od litery albo cyfry.

Pień: `main`, `master`, `trunk`, `HEAD`.

Tryb domyślny: `warn`.
