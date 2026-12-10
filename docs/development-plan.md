# Development Plan

One Go module. The service polls outages and posts a new or rescheduled match to a Telegram channel. Electricity uses `sedas`. Water uses `isu`.

Watch files live in `configs/`. `configs/electricity.yaml` is the file today. `configs/water.yaml` will be a second file in that same directory. Email stays out of this plan.

`config`, `street`, and `sedas` are done. Four packages remain: `state`, `telegram`, `isu`, and `watch`. `watch` is last because it calls the other three.

The repository layout:

```text
cmd/kesinti/main.go
internal/config
internal/street
internal/sedas
internal/isu
internal/state
internal/telegram
internal/watch
configs/electricity.yaml
configs/water.yaml
```

`main` loads each config file and calls `watch.Run` on that file's interval. For electricity, `watch` asks `sedas` once per district and neighbourhood. For water, `watch` asks `isu` once per hour and keeps a row when the configured neighbourhood appears in it. A new outage, or one whose time or place list has changed, goes to `telegram`. After a successful send, `state` stores the fingerprint. A failed send leaves the record unmarked, and the next run tries again.

The call flow is drawn in [watch-flow.puml](watch-flow.puml).

`sedas` does not import `street`. `street` does not know HTTP. `isu` does not import `sedas`. `watch` depends on a small notifier interface. `telegram` is the implementation that satisfies it today.

## Request and response

The street is not a request field. `sedas` posts `City`, `District`, and `Quarter` in the spelling of the site dropdowns: `KOCAELİ`, `DERİNCE`, `MERSINCIK`. Those three values are sent unchanged. A different case may not match the lists on the site.

`StartDate` is today in `Europe/Istanbul`. `EndDate` is that day plus `lookaheadDays`. The call below is the Mersincik request for 10–24 December 2026. Repeat it with `page=2` only when `Total` is greater than `pageSize`.

```bash
curl -sS -X POST "https://www.sedas.com/Home/PostPlannedListAll" \
  -H "Content-Type: application/x-www-form-urlencoded; charset=UTF-8" \
  -H "User-Agent: kesinti-bilgileri" \
  -H "X-Requested-With: XMLHttpRequest" \
  --data-urlencode "page=1" \
  --data-urlencode "pageSize=100" \
  --data-urlencode "City=KOCAELİ" \
  --data-urlencode "District=DERİNCE" \
  --data-urlencode "Quarter=MERSINCIK" \
  --data-urlencode "StartDate=2026-12-10" \
  --data-urlencode "EndDate=2026-12-24"
```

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

`configs/water.yaml` stops at the neighbourhood. ISU does not publish a street.

```yaml
kind: water
endpoint: https://isu.gov.tr/content/su-kesintisi

city: KOCAELİ
districts:
  - name: DERİNCE
    neighbourhoods:
      - name: MERSINCIK

interval: 1h
stateFile: state/water.json
```

`TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` stay in the environment. Channel setup is described in [telegram.md](telegram.md).

## ISU

`https://isu.gov.tr/content/su-kesintisi` returns the current list in an HTML table. There is no JSON endpoint and no paging. The table has two columns. The first is `İLÇE / MAHALLE`, and one cell can list several neighbourhoods separated by commas. The second is a sentence that contains the start and end, for example `10.12.2026 14:18 ile 10.12.2026 15:30 arasında … anlık su kesintisi`.

`isu` performs one GET and reads that table. A row is kept when its district and one of its neighbourhoods match the water config after Turkish folding. The street is not part of the match. These rows are current fault outages, not a planned calendar. A row leaves the table when the outage ends.

The page has no outage code. The state key is the district, the neighbourhood, and the time span parsed from the sentence. The same key and the same sentence are not announced again. A changed time or sentence is a new announcement.

## Steps

### 1. config

Load a YAML file from `configs/`. Require `kind`, `endpoint`, `city`, and at least one district. Each district has neighbourhoods, and each electricity neighbourhood has its own streets. Apply the defaults for lookahead, interval, and `state/electricity.json`. Reject an empty district, neighbourhood, or street list. The file today is `configs/electricity.yaml`. A water file with no streets is accepted in the `isu` step.

### 2. street

Fold Turkish letters and strip street suffixes (`Sokak`, `SK.`, `Cadde`, `CD.`). Tests cover `İ` / `I` / `ı`, config value `Semih` against response text `SEMİH SK.`, and `ATA` against `ATACAN`. Later packages call this package for every street comparison. The package does not build the SEDAŞ request.

### 3. sedas

Post the configured endpoint as form data and page through `PostPlannedListAll`. The form carries one district and one neighbourhood. It does not carry the street. Model `ZPKNO`, `ZIL`, `ZILCE`, `ZMAHALLE`, `ZCSBM`, the planned date, and the start and end times. Tests use `httptest`.

### 4. state

Persist a key and a fingerprint. Electricity uses `ZPKNO` and a fingerprint of the planned day, the time range, and the folded street list. Water uses the district, the neighbourhood, and the time span, and the fingerprint includes the sentence. Write to a temporary file, then rename it into place. The same fingerprint is not announced again. A changed fingerprint for the same key is a new announcement.

### 5. telegram

Read the bot token and the channel identifier from the environment. Post one message with `sendMessage`. Place names from the site stay in their original spelling.

### 6. watch and main

`watch.Run` reads one config file. `kind: electricity` fetches every neighbourhood through `sedas` and matches only that neighbourhood's streets. `kind: water` fetches the ISU page through `isu` once per run and matches the neighbourhood. It compares fingerprints and sends. It writes state only after a successful send. `cmd/kesinti/main.go` loads the config files, builds the clients, and repeats each run on that file's interval. Business rules do not live in `main`.

### 7. isu

GET `https://isu.gov.tr/content/su-kesintisi` and parse the two-column table. Return the district, the neighbourhoods, and the start and end read from the sentence. Match a configured neighbourhood inside a comma-separated cell. Tests use a saved HTML fixture. The package does not call SEDAŞ and does not filter by street. `config` accepts `configs/water.yaml` with neighbourhoods and no streets as part of this step.
