<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.cron-write

Blokuje zapis/zmianę/kasowanie plików harmonogramu cron agentowi i każdemu kontu spoza ról `official` i `service`.

Pokrywane ścieżki:
- `/etc/crontab`
- `/etc/cron.{d,hourly,daily,weekly,monthly}/`
- `/etc/anacrontab`
- `/var/spool/cron/`

Tryb domyślny: `block`.
