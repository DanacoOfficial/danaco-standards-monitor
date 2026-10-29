# code-text.debug-output

## Reguła
Kod produkcyjny nie zawiera śladów diagnostycznych: `fmt.Println`, `fmt.Printf`, `log.Print*` (Go), `console.log`,
`console.debug`, `console.info`, `debugger` (JavaScript, TypeScript), `print(` na początku linii (Python), `pp(`
(Ruby), `var_dump(` (PHP), `dbg!(` (Rust). Przy edycji ustaleniem jest wyłącznie wzrost liczby wystąpień.

## Źródło
Skill `engineering-discipline` (reguły kodu produkcyjnego Danaco): zakaz zakomentowanego kodu i logów diagnostycznych.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń na plik.
