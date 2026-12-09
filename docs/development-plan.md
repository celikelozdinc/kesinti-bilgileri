# Development Plan

One Go module. Six packages. The service polls planned electricity outages and posts a new or rescheduled match to a Telegram channel.

Watch files live in `configs/`. The only file today is `configs/electricity.yaml`. A water watch would be a second file in that same directory. Email and a neighbourhood filter stay out of this plan.

The repository layout:

```text
cmd/kesinti/main.go
internal/config
internal/street
internal/sedas
internal/state
internal/telegram
internal/watch
configs/electricity.yaml
```

`main` loads configuration and calls `watch.Run` on the configured interval. `watch` asks `sedas` once per district and neighbourhood. A new outage, or one whose time or street list has changed, goes to `telegram`. After a successful send, `state` stores the fingerprint. A failed send leaves the record unmarked, and the next run tries again.

The call flow is drawn in [watch-flow.puml](watch-flow.puml).

`sedas` does not import `street`. `street` does not know HTTP. `watch` depends on a small notifier interface. `telegram` is the implementation that satisfies it today.

## Request and response

The street is not a request field. `sedas` posts `City`, `District`, and `Quarter` in the spelling of the site dropdowns: `KOCAELİ`, `DERİNCE`, `MERSINCIK`. Those three values are sent unchanged. A different case may not match the lists on the site.

Streets belong to one neighbourhood. A name listed under Mersincik is matched only in the Mersincik response. Another neighbourhood does not inherit that list.

The configured street is applied only while reading the response. `ZCSBM` is the cadde/sokak list on each row. Comparison folds Turkish letters and strips a trailing type such as `Sokak` or `SK.`, so the config value `Semih` matches the response text `SEMİH SK.`. A short name such as `ATA` does not match `ATACAN`.

The module path follows the GitHub repository and is fixed in `go.mod` when the config package is added.

## Configuration

`configs/electricity.yaml` is the first file. The outage URL lives there, so a changed endpoint does not require a code change.

```yaml
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll

city: KOCAELİ
districts:
  - name: DERİNCE
    neighbourhoods:
      - name: MERSINCIK
        streets:
          - Semih

lookaheadDays: 14
interval: 1h
stateFile: state/electricity.json
```

`TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` stay in the environment. Channel setup is described in [telegram.md](telegram.md).

## Steps

### 1. config

Load a YAML file from `configs/`. Require `kind`, `endpoint`, `city`, and at least one district. Each district has neighbourhoods, and each neighbourhood has its own streets. Apply the defaults for lookahead, interval, and `state/electricity.json`. Reject an empty district, neighbourhood, or street list at load time. The file today is `configs/electricity.yaml`.

### 2. street

Fold Turkish letters and strip street suffixes (`Sokak`, `SK.`, `Cadde`, `CD.`). Tests cover `İ` / `I` / `ı`, config value `Semih` against response text `SEMİH SK.`, and `ATA` against `ATACAN`. Later packages call this package for every street comparison. The package does not build the SEDAŞ request.

### 3. sedas

Post the configured endpoint as form data and page through `PostPlannedListAll`. The form carries one district and one neighbourhood. It does not carry the street. Model `ZPKNO`, `ZIL`, `ZILCE`, `ZMAHALLE`, `ZCSBM`, the planned date, and the start and end times. Tests use `httptest`.

### 4. state

Persist `ZPKNO` and a fingerprint of the planned day, the time range, and the folded street list. Write to a temporary file, then rename it into place. The same fingerprint is not announced again. A changed time or street list is a new announcement.

### 5. telegram

Read the bot token and the channel identifier from the environment. Post one message with `sendMessage`. Place names from the site stay in their original spelling.

### 6. watch and main

`watch.Run` fetches every neighbourhood and matches only that neighbourhood's streets, compares fingerprints, and sends. It writes state only after a successful send. `cmd/kesinti/main.go` loads the config, builds the clients, and repeats the run on the configured interval. Business rules do not live in `main`.
