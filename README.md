# go-ez-currency

A small CLI that converts an amount between two currencies using live European
Central Bank rates (via the free, no-key [Frankfurter](https://frankfurter.dev)
API). It supports colored output, a configurable on-disk cache and a
whitelist/blacklist of currencies.

The set of supported currencies is whatever the Frankfurter API exposes
(USD, EUR, GBP, JPY, CNY, RUB, …). Run `go-ez-currency list` to see the full,
current list. Asking for a currency the API doesn't know fails cleanly with a
non-zero exit code (see the examples below).

## Install / build

```bash
make build          # produces bin/go-ez-currency
# or
go build -o bin/go-ez-currency ./cmd/go-ez-currency
```

## Running it

After `make build` the binary lives at `bin/go-ez-currency` (on Windows it is
`bin/go-ez-currency.exe`). Or run straight from source without building:
`go run ./cmd/go-ez-currency <args>`.

On Windows PowerShell, run it with a path prefix and keep the `.exe` — PowerShell
does not run programs from the current directory by name alone:

```powershell
.\bin\go-ez-currency.exe list
.\bin\go-ez-currency.exe --amount 100 --from USD --to EUR
```

Note that `list` is a sub-command, not a flag: it is `go-ez-currency list`, not
`--list`.

Flags `--amount`, `--from`, `--to` are required for a conversion, their order
does not matter, and currency codes are case-insensitive (`usd` == `USD`).

### Examples

Convert an amount:

```console
$ go-ez-currency --amount 100 --from USD --to EUR
100.00 USD = 86.19 EUR  (rate 0.86186 on 2026-06-16)

$ go-ez-currency --amount 250 --from EUR --to USD
250.00 EUR = 290.08 USD  (rate 1.1603 on 2026-06-16)

# lowercase codes work too
$ go-ez-currency --amount 1000 --from usd --to gbp
1000.00 USD = 745.02 GBP  (rate 0.74502 on 2026-06-16)
```

List every supported currency:

```console
$ go-ez-currency list
AED  United Arab Emirates Dirham (د.إ)
AFN  Afghan Afghani (؋)
ALL  Albanian Lek (L)
...
```

Run from source, or with a specific config file:

```console
$ go run ./cmd/go-ez-currency --amount 1 --from USD --to JPY
$ go-ez-currency --config ./config.yaml --amount 1 --from USD --to GBP
```

### Errors and exit codes

The command exits `0` on success and `1` on any error, printing the reason to
stderr:

```console
# malformed currency code
$ go-ez-currency --amount 1 --from XXX1 --to EUR
Error: --from "XXX1": currency code must be 3 letters
# exit code 1

# currency the provider doesn't know
$ go-ez-currency --amount 5 --from USD --to ZZZ
Error: get rate USD->ZZZ: currency not supported by provider: invalid currency: ZZZ
# exit code 1

# currency disallowed by your config's blacklist
$ go-ez-currency --amount 1 --from USD --to JPY
Error: --to JPY: currency blocked by config
# exit code 1
```

## Configuration

Config is optional. When absent, defaults are used. The default location is:

- Linux:   `~/.config/go-ez-currency/config.yaml`
- macOS:   `~/Library/Application Support/go-ez-currency/config.yaml`
- Windows: `%AppData%\go-ez-currency\config.yaml`

```yaml
cache:
  enabled: true
  ttl: 12h            # how long a fetched rate stays fresh
currencies:
  whitelist: []       # if non-empty, only these are allowed
  blacklist: []       # always blocked; takes priority over the whitelist
api:
  base_url: "https://api.frankfurter.dev/v2"
```

Rates are cached as JSON under the OS cache directory
(`<os-cache-dir>/go-ez-currency`). A repeated conversion within `ttl` is served
from disk without hitting the network. A broken or missing cache never fails the
command — it just falls back to a network request.

## Development

```bash
make test    # go test -race -cover ./...
make lint    # golangci-lint
make vuln    # govulncheck
make build
```

## Layout

```
cmd/go-ez-currency/   thin entrypoint: os.Exit(cli.Execute())
internal/
  cli/        Cobra commands, flag parsing, dependency wiring
  config/     Config struct, defaults, YAML loading (Viper)
  currency/   code normalization + whitelist/blacklist policy
  rates/      RateProvider interface, Frankfurter HTTP client, cache decorator
  cache/      low-level file store (JSON + TTL, atomic writes)
  output/     terminal rendering (lipgloss, color when attached to a TTY)
```

The domain depends only on the `rates.RateProvider` interface, so the upstream
API can be swapped by writing a new implementation — the cache and CLI are
unaffected.
