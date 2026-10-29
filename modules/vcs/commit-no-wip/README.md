# vcs.commit-no-wip

Blokuje zapis commitu, którego pierwsza linia zawiera znacznik pracy w toku: `WIP`, `work-in-progress`, `TODO`, `FIXME`, `XXX`, `placeholder`, `debug`, `chwilowo`, `tymczasowo` (lub formy pokrewne). Rozpoznaje bez względu na wielkość liter.

Standard: do głównej gałęzi trafiają gotowe commity; znaczniki pracy w toku rozstrajają generator dziennika zmian i czynią historię nieczytelną.

Tryb domyślny: `block`.
