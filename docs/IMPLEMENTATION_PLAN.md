# Implementation Plan — CLI-конвертер валют `go-ez-currency`

> **Формат документа:** agent-ready спецификация. Содержит точные сигнатуры, контракты
> пакетов и досконально расписанные архитектурные решения, чтобы по нему мог работать
> ИИ-агент. Учебные пояснения для новичка помечены 🎓.

---

## 1. Context (зачем и что)

Репозиторий — пустой скелет: настроенный тулчейн (golangci-lint, govulncheck, `Makefile`,
раскладка `cmd/` + `internal/`) и `main.go` с «Hello». Кода нет.

Нужен CLI: принимает **сумму**, **исходную** и **целевую** валюту, ходит к бесплатному API
курсов, печатает результат. Дополнительно: команда `list`, цветной вывод, файловый кэш с
настраиваемым TTL, конфиг-файл (TTL кэша + whitelist/blacklist валют).

Проект учебный, заказчик — новичок в Go. План объясняет каждое решение.

## 2. Зафиксированные решения

| Тема | Выбор | Почему |
|------|-------|--------|
| API | **Frankfurter v2** (`api.frankfurter.dev/v2`) | Бесплатно, без ключа, данные ЕЦБ |
| Ввод | Флаги `--amount --from --to` | Самодокументируется, порядок не важен |
| Каркас | **Cobra** + **Viper** | Индустриальный стандарт; Viper — пара к Cobra |
| Конфиг | YAML в OS config dir | TTL кэша (`12h`) + whitelist/blacklist |
| Кэш | JSON-файл в OS cache dir, TTL | Меньше сети, частичный оффлайн |
| Вывод | **lipgloss** (уже в deps) | Цветной результат |
| Тесты | table-driven + `httptest` | `make test` готов |

> ⚠️ Frankfurter (данные ЕЦБ) **не содержит RUB**. ~30 фиатных валют (USD, EUR, GBP, JPY,
> CNY…). Это плата за API без ключа. Замена API затрагивает только пакет `rates` (см. §5.B).

## 3. API Frankfurter v2 — проверенные ответы (важно для агента)

Формы ответов **проверены живым запросом** при планировании (схема отличается от старой v1!):

**Курс пары** — `GET /v2/rate/{BASE}/{QUOTE}` (используем для конвертации):
```json
{"date":"2026-06-16","base":"USD","quote":"EUR","rate":0.86186}
```

**Список валют** — `GET /v2/currencies` (для команды `list`), **массив объектов**:
```json
[
  {"iso_code":"AED","iso_numeric":"784","name":"United Arab Emirates Dirham","symbol":"د.إ","start_date":"1996-04-11","end_date":"2026-06-16"},
  {"iso_code":"AFN","iso_numeric":"971","name":"Afghan Afghani","symbol":"؋","start_date":"1999-01-04","end_date":"2026-06-16"}
]
```

> ⚠️ Старый эндпоинт `/v2/latest?...` отдаёт **404** — не использовать.
> Базовый URL делаем настраиваемым (`config.api.base_url`), дефолт `https://api.frankfurter.dev/v2`.

## 4. Структура модулей

🎓 **Главное решение — слои.** Отделяем CLI (общение с человеком) от домена (конвертация)
от инфраструктуры (HTTP, файлы). Каждый слой тестируется и меняется независимо.

```
cmd/go-ez-currency/main.go   # тонкая точка входа: os.Exit(cli.Execute())
internal/
  cli/        root.go, list.go   # Cobra-команды, парсинг флагов, печать
  config/     config.go          # структура Config, дефолты, загрузка (Viper)
  rates/      model.go, client.go, caching.go, convert.go, errors.go
              # домен: интерфейс RateProvider, HTTP-клиент, кэш-декоратор, математика
  cache/      store.go           # низкоуровневый файловый стор (read/write JSON + TTL)
  output/     render.go          # форматирование через lipgloss
internal/currency/ validate.go   # нормализация кода + whitelist/blacklist
```

🎓 `internal/` = приватные пакеты (Go запрещает импорт извне модуля). `main.go` тонкий,
т.к. в `main` нельзя вернуть `error` и трудно тестировать.

---

## 5. Сложные архитектурные решения (досконально)

Это ядро плана. Каждое решение — с сигнатурами, чтобы агент реализовал однозначно.

### 5.A. Связывание зависимостей без глобальных переменных (DI через замыкания)

🎓 **Проблема:** в Cobra обработчик имеет фиксированную сигнатуру
`RunE func(cmd *cobra.Command, args []string) error` — туда нельзя «передать» наш клиент,
конфиг и т.п. Соблазн — глобальные переменные. Это плохо: глобалы мешают тестам и создают
скрытые связи.

🎓 **Решение — фабрики команд + замыкания.** Зависимости собираем один раз в `Execute()`
и «захватываем» их в замыкание `RunE`.

```go
// internal/cli/root.go
type deps struct {
    cfg      config.Config
    provider rates.RateProvider // уже обёрнут кэшем (см. 5.B)
    out      *output.Renderer
}

func Execute() int {
    cfg, err := config.Load(configPathFromArgs())
    if err != nil { fmt.Fprintln(os.Stderr, "config:", err); return 1 }

    base := rates.NewFrankfurterClient(cfg.API.BaseURL, 10*time.Second)
    store := cache.NewStore(cache.DefaultDir("go-ez-currency"))
    provider := rates.NewCachingProvider(base, store, cfg.Cache) // декоратор
    d := &deps{cfg: cfg, provider: provider, out: output.New(os.Stdout)}

    root := newRootCmd(d)
    root.AddCommand(newListCmd(d))
    if err := root.Execute(); err != nil { return 1 } // ошибку печатает Cobra
    return 0
}

func newRootCmd(d *deps) *cobra.Command { /* флаги + RunE замыкает d */ }
```

🎓 Зачем: `newRootCmd(d)` тестируется подстановкой фейкового `d.provider`. Никаких глобалов.

### 5.B. `RateProvider` + кэш как декоратор (ключевой паттерн)

🎓 **Проблема:** кэш не должен «протекать» в HTTP-клиент, а клиент не должен знать про кэш.
**Решение — паттерн «декоратор»:** и реальный клиент, и кэширующая обёртка реализуют один
интерфейс. Команды зависят только от интерфейса.

```go
// internal/rates/client.go
type RateProvider interface {
    GetRate(ctx context.Context, from, to string) (Rate, error)
    ListCurrencies(ctx context.Context) ([]Currency, error)
}

// Реальный клиент
type FrankfurterClient struct{ baseURL string; http *http.Client }
func NewFrankfurterClient(baseURL string, timeout time.Duration) *FrankfurterClient
func (c *FrankfurterClient) GetRate(ctx, from, to) (Rate, error)        // GET /v2/rate/{from}/{to}
func (c *FrankfurterClient) ListCurrencies(ctx) ([]Currency, error)     // GET /v2/currencies

// internal/rates/caching.go — обёртка, тоже RateProvider
type CachingProvider struct {
    inner RateProvider
    store *cache.Store
    cfg   config.CacheConfig
}
func NewCachingProvider(inner RateProvider, store *cache.Store, cfg config.CacheConfig) *CachingProvider
func (p *CachingProvider) GetRate(ctx, from, to) (Rate, error) {
    // 1) cfg.Enabled? иначе сразу inner
    // 2) store.Get(key=from→to) свежий (< cfg.TTL)? → вернуть
    // 3) inner.GetRate → store.Set → вернуть
    // промах/битый кэш — НЕ фатально: лог + поход в inner
}
```

🎓 Выгода: заменить Frankfurter на другой API = написать новую реализацию `RateProvider`,
ничего больше не трогая. Кэш переиспользуется с любым провайдером.

### 5.C. Модель ошибок и коды выхода

🎓 **Решение:** доменные «сторожевые» (sentinel) ошибки + оборачивание `%w`. Cobra
печатает финальную ошибку и возвращает ненулевой код.

```go
// internal/rates/errors.go  и  internal/currency/validate.go
var (
    ErrUnsupportedCurrency = errors.New("currency not supported by provider")
    ErrCurrencyBlocked     = errors.New("currency blocked by config")
    ErrInvalidCode         = errors.New("currency code must be 3 letters")
    ErrAPIUnavailable      = errors.New("rates API unavailable")
)
// Оборачивание с контекстом: fmt.Errorf("get rate %s→%s: %w", from, to, ErrAPIUnavailable)
```

В `newRootCmd`: `cmd.SilenceUsage = true` и `cmd.SilenceErrors = false`.
🎓 `SilenceUsage=true` — чтобы при ошибке выполнения не вываливать длинный help (help нужен
только при ошибке *парсинга* флагов). Cobra сам печатает ошибку в stderr и `Execute()`
вернёт её → `Execute()` (наш) вернёт код 1.

### 5.D. Конфиг и парсинг `time.Duration` (тонкое место Viper)

```go
// internal/config/config.go
type Config struct {
    Cache      CacheConfig      `mapstructure:"cache"`
    Currencies CurrencyConfig   `mapstructure:"currencies"`
    API        APIConfig        `mapstructure:"api"`
}
type CacheConfig struct {
    Enabled bool          `mapstructure:"enabled"`
    TTL     time.Duration `mapstructure:"ttl"`
}
type CurrencyConfig struct {
    Whitelist []string `mapstructure:"whitelist"`
    Blacklist []string `mapstructure:"blacklist"`
}
type APIConfig struct{ BaseURL string `mapstructure:"base_url"` }

func Load(path string) (Config, error)
```

Реализация `Load`:
- `viper.SetDefault`: `cache.enabled=true`, `cache.ttl="12h"`, `api.base_url=".../v2"`,
  whitelist/blacklist — пустые.
- Путь: `--config` → иначе `os.UserConfigDir()/go-ez-currency/config.yaml`.
  **Отсутствие файла — не ошибка** (используем дефолты).
- 🎓 **Тонкость:** `viper.Unmarshal` по умолчанию НЕ парсит строку `"12h"` в
  `time.Duration`. Нужен decode hook:
  `viper.Unmarshal(&cfg, viper.DecodeHook(mapstructure.StringToTimeDurationHookFunc()))`.
  Без этого `ttl` молча станет нулём — частая ошибка новичка.

Дефолтный `config.yaml`:
```yaml
cache:   { enabled: true, ttl: 12h }
currencies: { whitelist: [], blacklist: [] }
api:     { base_url: "https://api.frankfurter.dev/v2" }
```

### 5.E. Валидация валют: таблица истинности whitelist/blacklist

🎓 Чистая функция без побочных эффектов — легко тестировать.

```go
// internal/currency/validate.go
func Normalize(code string) (string, error)             // trim+UPPER, проверка ^[A-Z]{3}$ → ErrInvalidCode
func IsAllowed(code string, cfg config.CurrencyConfig) error // ErrCurrencyBlocked или nil
```

**Правила (blacklist приоритетнее whitelist):**

| В blacklist | whitelist пуст | В whitelist | Итог |
|:---:|:---:|:---:|:---|
| да | — | — | заблокировано (`ErrCurrencyBlocked`) |
| нет | да (пуст) | — | разрешено |
| нет | нет (непуст) | да | разрешено |
| нет | нет (непуст) | нет | заблокировано |

Сравнение — после `Normalize` (регистронезависимо). Это даёт «обрезание функционала».

### 5.F. Атомарная запись кэша и его формат

🎓 **Проблема:** если процесс упадёт во время записи — получим битый JSON. **Решение:**
писать во временный файл и атомарно переименовать (`os.Rename`).

```go
// internal/cache/store.go
type entry struct {
    FetchedAt time.Time `json:"fetched_at"`
    Rate      float64   `json:"rate"`
    Date      string    `json:"date"`
}
type Store struct{ dir string }
func NewStore(dir string) *Store
func DefaultDir(app string) string                         // os.UserCacheDir()/app
func (s *Store) Get(key string, ttl time.Duration) (entry, bool) // bool=false если нет/протух/битый
func (s *Store) Set(key string, e entry) error             // temp-файл → os.Rename
```
- `key` для пары: `"USD_EUR"`. Имя файла: `key + ".json"`.
- 🎓 `Get` при любой проблеме (нет файла, JSON битый, протух) возвращает `false` — вызывающий
  идёт в сеть. Кэш — оптимизация, его сбой не должен ронять программу.

---

## 6. Контракты пакетов (сводка сигнатур для агента)

```go
// internal/rates/model.go
type Rate struct {
    Base, Quote, Date string
    Value             float64   // JSON: rate
}
type Currency struct {
    Code, Name, Symbol string   // JSON: iso_code, name, symbol
}

// internal/rates/convert.go
func Convert(amount, rate float64) float64 // amount*rate; округление делает output

// internal/output/render.go
type Renderer struct{ w io.Writer; color bool }
func New(w io.Writer) *Renderer                       // color = isatty(w)
func (r *Renderer) Result(amount float64, from string, res Rate)
func (r *Renderer) Currencies(list []Currency)
```

🎓 Про деньги и `float64`: float неточен (0.1+0.2≠0.3). Для учебного проекта — ок,
вывод округляем до 2 знаков. Заметка на будущее: продакшн → `shopspring/decimal`.

---

## 7. Шаги реализации (упорядоченно, для агента)

1. `internal/config` — структуры, дефолты, `Load`, decode hook для duration + тесты (5.D).
2. `internal/currency` — `Normalize`, `IsAllowed` + table-тесты по таблице 5.E.
3. `internal/cache` — `Store` (Get/Set, атомарная запись) + тесты на TTL/битый файл (5.F).
4. `internal/rates` — `model.go`, `FrankfurterClient` (реальный HTTP, §3), `errors.go`.
5. `internal/rates/caching.go` — `CachingProvider` (декоратор, 5.B) + тесты с фейк-провайдером.
6. `internal/rates/convert.go` — `Convert` + table-тесты.
7. `internal/output` — `Renderer` (lipgloss, цвет по isatty).
8. `internal/cli` — `root.go` (флаги, валидация→provider→convert→render), `list.go`,
   связывание `deps` (5.A), `SilenceUsage` (5.C).
9. `cmd/go-ez-currency/main.go` — `os.Exit(cli.Execute())`.
10. `go mod tidy` (переведёт cobra/viper/lipgloss в прямые `require`), `make lint`,
    `make test`, `make vuln`. Короткий README.

## 8. Стратегия тестирования

- `config`: дефолты без файла; парсинг `ttl: 12h` (regression на decode hook).
- `currency`: вся таблица истинности 5.E; невалидные коды.
- `cache`: свежий/протухший TTL, отсутствующий и битый файл (`t.TempDir()`).
- `rates/client`: `httptest.Server` с реальными формами JSON из §3; не-200 → `ErrAPIUnavailable`; таймаут.
- `rates/caching`: фейковый `RateProvider` считает вызовы → попадание/промах кэша.
- `rates/convert`: table-тесты математики/округления.
- Запуск: `make test` (`go test -race -cover ./...`).

## 9. Верификация (приёмка)

```bash
make build
./bin/go-ez-currency --amount 100 --from USD --to EUR   # корректная сумма + курс/дата
./bin/go-ez-currency list                                # список валют
# с blacklist: [JPY] в конфиге:
./bin/go-ez-currency --amount 1 --from USD --to JPY      # ErrCurrencyBlocked, код≠0, stderr
./bin/go-ez-currency --from XXX --to EUR --amount 1      # ErrInvalidCode
# повтор конвертации в пределах 12h → без сети (кэш-файл присутствует)
make lint && make test && make vuln
```

## 10. Глоссарий для новичка

- **Декоратор** — обёртка, реализующая тот же интерфейс и добавляющая поведение (кэш).
- **Sentinel error** — заранее объявленная ошибка-маркер; сравнивается через `errors.Is`.
- **`%w`** — обёртывание ошибки в `fmt.Errorf` с сохранением причины.
- **`RunE` vs `Run`** — версия с `E` возвращает `error`; всегда используем её.
- **decode hook (mapstructure)** — функция, конвертирующая строку в нужный тип при анмаршале.
- **`t.TempDir()`** — временная папка теста, удаляется автоматически.
- **isatty** — проверка, что вывод идёт в терминал (тогда включаем цвет).
