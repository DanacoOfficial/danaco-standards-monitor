# agent-control.relative-path-in-reply

## Reguła
Odpowiedź agenta podaje ścieżki plików wyłącznie w pełnej postaci bezwzględnej. Ścieżką względną jest fragment
w znacznikach kodu, który zawiera `/`, nie zaczyna się od `/`, `~`, `$` ani adresu URL i kończy rozszerzeniem pliku
albo `/`. Bloki kodu ogrodzonego są pomijane.

## Źródło
Decyzja Danaco Official z 29.10.2026: katalog roboczy sesji jest inny niż katalog sesji, ścieżka względna nie
otwiera się w podglądzie aplikacji.

## Działanie
Wyzwalacz: `message.reply`. Waga: `warning`. Tryb domyślny: `block` (wymusza turę z poprawką; tekst już pokazany
nie jest cofany). Najwyżej 5 ustaleń na odpowiedź.
