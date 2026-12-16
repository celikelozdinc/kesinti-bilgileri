# cmd/watch

`cmd/watch/main.go` is the long-running electricity notifier. It repeats a poll on the interval from the watch file, posts a new or changed match to the Telegram channel, and records that match only after the send succeeds.

Run it from the repository root:

```bash
go run ./cmd/watch
```

Two flags select the files:

```bash
go run ./cmd/watch -config configs/electricity.yaml -telegram configs/telegram.yaml
```

`-config` defaults to `configs/electricity.yaml`. `-telegram` defaults to `configs/telegram.yaml`. The telegram file holds the bot token and the channel id. It is listed in `.gitignore`.

On startup the program loads both files, opens the state file named by `stateFile`, and sends one acknowledgement: `Kesinti takibi çalışıyor.` A failed acknowledgement is logged and the loop still starts. `kind` must be `electricity`. Any other kind exits with status 1 until water is implemented.

`watch.Run` calls the poll immediately, then again after each `interval`, until the process receives interrupt or SIGTERM. That stop exits with status 0. A task error is logged and the next interval still runs.

Each poll uses today in `Europe/Istanbul` through `lookaheadDays`. It requests SEDAŞ once per district and neighbourhood. The street is not sent. A row is kept when `ZCSBM` matches a street of that neighbourhood. One kept outage produces one channel message:

```text
Planlı elektrik kesintisi
DERİNCE MERSINCIK
SEMİH SK.
16.12.2026 11:00–13:00
Kod: 106327
```

Place names stay in the spelling returned by the site. The state key is `ZPKNO`. The fingerprint is the planned day, the start, the end, and the folded street list. The same key and the same fingerprint are not sent again. A changed time or street list is a new message. The state file is written only after `Send` returns success. A failed fetch or send leaves that record unmarked, and the next interval tries it again.

The call flow is drawn in [watch-flow.puml](watch-flow.puml). This command does not replace the one-shot viewer. That program is documented in [kesinti.md](kesinti.md). Water is not polled here.
