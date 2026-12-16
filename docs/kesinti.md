# cmd/kesinti

`cmd/kesinti/main.go` is a one-shot viewer. It asks SEDAŞ once for the configured address and logs which rows match. The process then exits.

Run it from the repository root:

```bash
go run ./cmd/kesinti
```

The default file is `configs/electricity.yaml`. Pass another watch file with `-config`:

```bash
go run ./cmd/kesinti -config configs/electricity.yaml
```

The date window is today in `Europe/Istanbul` through `lookaheadDays`. For each district and neighbourhood the program posts that neighbourhood to the configured endpoint. The street is not part of the request. Each `ZCSBM` value is split on commas and compared with the streets of that neighbourhood only.

A matching row is logged as `row kept`, with the outage code, the matched street text, the planned day, and the start and end. A row with no configured street is logged as `row dropped`. After each neighbourhood the program logs `rows kept`.

This command does not send a Telegram message, does not open the state file, and does not repeat. A failed config load, timezone load, or SEDAŞ request exits with status 1.

The call flow is drawn in [kesinti-flow.puml](kesinti-flow.puml). The scheduled program is documented in [watch.md](watch.md).
