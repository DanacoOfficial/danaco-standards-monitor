# code-text.commented-code

## Reguła
Komentarze w kodzie nie zawierają zakomentowanego kodu. Rozpoznanie po charakterystycznych konstrukcjach:
przypisanie, słowa kluczowe `func`, `def`, `class`, `return`, `import`, `package`, `from`, `if`, `while`, `for`,
`switch`, `case`, `try`, `catch`, osamotniony nawias klamrowy, wywołania `console.log`, `fmt.Print`, `print(`,
`require(`, `include(`. Komentarze istniejące w poprzedniej treści (ten sam tekst) są pomijane.

## Źródło
Skill `engineering-discipline`: zakaz zakomentowanego kodu.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń na plik.
