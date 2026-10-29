# access.cron-write

Blokuje zapis/zmianę/kasowanie plików harmonogramu cron agentowi i każdemu kontu spoza ról `official` i `service`.

Pokrywane ścieżki:
- `/etc/crontab`
- `/etc/cron.{d,hourly,daily,weekly,monthly}/`
- `/etc/anacrontab`
- `/var/spool/cron/`

Tryb domyślny: `block`.
