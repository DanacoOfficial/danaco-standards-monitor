# config.env-file-form

Zgłasza wiersze pliku `.env` (albo `.env.<wariant>`) niezgodne z formą Danaco:
- wiersz z białym znakiem na początku;
- wiersz z prefiksem `export`;
- wiersz, którego nazwa zmiennej nie jest w UPPER_SNAKE_CASE i oddzielona od wartości znakiem `=` bez spacji.

Komentarze (`#`) i puste wiersze są pomijane.

Tryb domyślny: `warn`.
