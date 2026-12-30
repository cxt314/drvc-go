# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Rideshare app for the Dancing Rabbit Vehicle Co-op (DRVC): records trips in monthly per-vehicle mileage logs, splits trip costs among members, and exports QuickBooks Online (QBO) invoices. Go, server-rendered `html/template`, HTMX, Bootstrap 5 (all front-end libraries come from CDNs; there is no JS build step), Postgres.

## Commands

```bash
./run.sh                                   # build to ./drvc-build and run on :8080 (run from the repo root)
go build ./...                             # compile check
go vet ./...
go test ./cmd/web -run TestRoutes -v       # single test
goose create <name> sql                    # new migration (GOOSE_* env vars are set by the devcontainer)
goose status
```

- Templates and static files are read from paths relative to the working directory, so the binary must run from the repo root.
- The app needs Postgres. The devcontainer provides it at `127.0.0.1:5432` and sets `DATABASE_URL`, `IS_PRODUCTION` and `USE_CACHE`. Only the exact value `"false"` disables the last two; unset means production cookies and cached templates. With `USE_CACHE=false`, template edits show up without a restart.
- Migrations in `cmd/web/migrations` are embedded in the binary and applied automatically at startup, so running the app migrates whatever `DATABASE_URL` points to.
- `database.yml.example` is not used by the Go code.

### Tests

- `TestRun` in `cmd/web` needs a live database and panics without one. The other tests in that package don't.
- `internal/handlers` tests run with an empty `driver.DB`, so they can only cover pages and functions that don't query the database.

## Architecture

Request flow: `cmd/web/routes.go` (chi) → methods on `handlers.Repository` → `repository.DatabaseRepo` interface → `dbrepo.postgresDBRepo` (raw SQL via `database/sql` + pgx). `run()` in `cmd/web/main.go` wires everything; `handlers.Repo`, and the `app` variables in `render` and `helpers`, are package globals set there.

Adding a DB operation means changing the interface in `internal/repository/repository.go` and the matching `pg*.go` file (users are in `postgres.go`).

### Conventions

- **Columns:** each `pg*.go` file has column-list constants (e.g. `memberCols`) shared by its queries. Their order must match the insert arguments and the `Scan` calls, so adding a column means updating all of these plus the `UPDATE` statement, model, `helpers/parseforms.go` and template. Multi-statement writes go through `runInTx` / `runInTxReturnID`.
- **URL parameters:** handlers split `r.RequestURI` on `/` and index by position instead of using `chi.URLParam`. Changing a route's shape breaks its handler silently, and `RequestURI` includes the query string.
- **Forms:** validate with `forms.New(r.PostForm)`, then fill the model with `helpers.ParseFormTo*`. Some handlers never call `ParseForm` before reading `r.PostForm`; they rely on the nosurf middleware having parsed it. Every POST form needs a hidden `csrf_token` input.
- **Templates:** every `*.page.tmpl` is parsed together with all `*.layout.tmpl` files. Pages receive `models.TemplateData`, mostly through its `Data` map. Session keys `flash`, `error` and `warning` become notifications. The `fdate` function in `render.go` is declared but never registered with `.Funcs`, so templates can't use it.
- **HTMX:** trip add/edit/delete handlers render several named fragments from `templates/trips.layout.tmpl` into one buffer with `render.PartialHTMX`, using `hx-swap-oob` to update the table, distance and new-trip form together.

### Mileage logs and trips

- `GetMileageLogByID` returns trips newest first (`start_mileage DESC`). `calcLastOdometerValue` relies on `Trips[0]` being the latest, and CSV export reverses the slice in place.
- Trips are meant to be contiguous: a new trip starts at the previous trip's end. The user types only the last three digits of the end mileage, and client-side JS builds the full value.
- Editing a trip's end mileage affects later trips (`updateFutureTripMileages`): a change of exactly 1000 is treated as a rollover correction and shifts all later trips; a smaller change only moves the next trip's start. Deleting a trip does not adjust its neighbors.

### Billing

- Money is `models.USD`, an integer number of cents, stored as `INTEGER`.
- `Trip.Cost()` picks a `BillingMethod`: any trip with `LongDistanceDays != 0` uses the long-distance day rates hardcoded in `models/mileagelogs.go`; otherwise the vehicle's `BillingType` ("Basic" or "Truck") decides. Truck trips can use a secondary rate, which skips the minimum fee. An unknown billing type costs $0.
- Billing is computed on each request and never stored, so changing a vehicle's rates changes past months too.
- `calcPerMemberBillings` splits each trip evenly among riders, summing as floats and rounding only at the end. It returns only the members passed in, and callers pass active members, so shares of deactivated members drop out of summaries and invoices. The total trip cost vs. total member billings figures on the billing page are the check for this.
- Billing summaries key logs by vehicle name, so two logs for the same vehicle and month overwrite each other in the summary. `create-logs` does not check for existing logs.
- QBO invoice export: the customer is `Member.QBOName`, falling back to `Name`; the customer "DRVC" is skipped; the line's class is `Vehicle.QBOClass`.

The `Reservation` model, handlers and templates are leftover sample code from a course, not a product feature.
