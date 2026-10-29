# code-text.shell-shebang

## Reguła
Nowy skrypt powłoki (`.sh`, `.bash`, `.zsh`) zaczyna się od dyrektywy `#!…`. Edycja istniejącego pliku nie jest
oceniana.

## Źródło
POSIX i konwencja Linux: skrypt uruchamialny zaczyna się od shebangu.

## Działanie
Wyzwalacz: `file.write` dla plików powłoki. Waga: `warning`. Tryb domyślny: `warn`.
