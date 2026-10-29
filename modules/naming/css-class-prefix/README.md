# naming.css-class-prefix

Zgłasza klasy CSS bez przedrostka komponentu Danaco. Każdy panel/widok ma własny przedrostek, by style nie nakładały się między komponentami.

Dopuszczone przedrostki (segment przed pierwszym myślnikiem, małe litery): `danaco`, `app`, `page`, `shell`, `panel`, `view`, `nav`, `tab`, `menu`, `toolbar`, `card`, `widget`, `list`, `grid`, `row`, `col`, `form`, `field`, `input`, `btn`, `icon`, `status`, `state`, `badge`, `dialog`, `popover`, oraz modyfikatory `is`, `has`, `u`, `l`.

Nie zgłasza klas pseudo- (CSS vendor prefixes zaczynają się od myślnika, więc regex pomija).

Tryb domyślny: `warn`.
