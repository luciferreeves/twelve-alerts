# Pulse

Pulse is a Go alert engine for Twelve Data. Set a price target, combine it with technical indicators or earnings data, and see when the rule would have fired in the past.

[Open Pulse](https://twelve-alerts.shifoo.thatcomputerscientist.com/) · [OpenAPI schema](https://twelve-alerts.shifoo.thatcomputerscientist.com/openapi.json)

The dashboard and API are public. Anyone with a workspace ID can read its alerts and change its rules.

## Try it in the browser

1. Open **New rule**. Set **Symbols** to `AAPL`, choose **Price** → **crosses above** → **Number** and enter `355`.
2. Click **Create rule**, open it under **Rules** and select **Run backtest**.
3. Look for dates when Apple closed above $355 after closing at or below it the previous trading day. Historical results stay separate from live **Activity**.

## What Pulse supports

- **Live alerts.** Watch one or more symbols over WebSocket. Combine price with SMA, EMA, RSI, MACD, Bollinger Bands or ROC on `1min`, `5min` and `1h` candles.
- **Daily rules and backtests.** Nest `all` and `any` conditions to combine daily closes, `1day` indicators and fundamentals. [Backtests](app/daily/service/backtest.go) count only days with a closed candle for each symbol.
- **Fundamentals and earnings.** Read a value such as `earnings.earnings.0.surprise_prc` through a [field path](app/market/service/fields.go). The current value applies to the full backtest. A comparison with a missing field is false.
- **Company news.** Use `{"news":{}}` as the rule's condition to receive one alert per new company announcement from `/press_releases`.
- **Dashboard.** Manage a watchlist, inspect charts, build rules and review alerts in the [HTMX and templ interface](app/desk/views).

Price-only rules support both live alerts and daily backtests. A rule mixing intraday indicators with daily indicators or fundamentals returns `400` with a reason.

## Run locally

Use Go 1.27.5 and Make. For live prices, charts, daily data and company releases, set `TWELVE_DATA_API_KEY` in the environment or in a local `.env` file. The evaluation example below works without a key.

```sh
git clone https://github.com/luciferreeves/twelve-alerts.git
cd twelve-alerts
make run
```

Open [localhost:8080](http://localhost:8080). `make build` writes `bin/alerts`. `make dev` runs Air and regenerates the templ views.

### Docker

Export `TWELVE_DATA_API_KEY` in your shell to enable live data. Build and run from the repository root.

```sh
docker build -t twelve-alerts .
docker run --rm -p 8080:8080 -e TWELVE_DATA_API_KEY -v pulse-data:/data twelve-alerts
```

Run one instance per database. Keep `DATA_DIRECTORY` across restarts so SQLite can recover rules, alerts and market state. It defaults to `./data` locally and `/data` in the container.

## See exactly when a rule fires

In another terminal, send five prices to a fresh workspace and symbol. This example uses curl with `--json` support.

```sh
base=http://localhost:8080
run="demo-$(date +%s)-$$"
symbol="EVAL:$run"

curl -fsS -w '\n' "$base/users/$run/rules" --json @- <<JSON
{
  "name": "Above 100",
  "symbols": ["$symbol"],
  "condition": {"left":{"price":{}}, "op":"gt", "right":{"value":100}}
}
JSON

curl -fsS -w '\n' "$base/eval/ticks" --json @- <<JSON
{"ticks":[
  {"symbol":"$symbol", "price":99,  "timestamp":"2026-12-12T10:00:01Z"},
  {"symbol":"$symbol", "price":101, "timestamp":"2026-12-12T10:00:02Z"},
  {"symbol":"$symbol", "price":102, "timestamp":"2026-12-12T10:00:03Z"},
  {"symbol":"$symbol", "price":98,  "timestamp":"2026-12-12T10:00:04Z"},
  {"symbol":"$symbol", "price":103, "timestamp":"2026-12-12T10:00:05Z"}
]}
JSON

curl -fsS -w '\n' "$base/users/$run/alerts"
```

Expect `{"accepted":5}` and **two alerts**, at **101** and **103**. The price stays above the threshold at 102. The drop to 98 resets the rule. A successful tick response means the alerts are already readable. An out-of-order tick returns `400` and rolls back the entire request.

## How the engine works

### Finding rules for a tick

The [registry](app/rules/service/registry.go) compiles each rule on creation and indexes it under every symbol it watches. A BTC/USD tick looks up only rules for BTC/USD. Rules with the same indicator settings share one [incremental calculation](app/indicators/calculation.go) per symbol.

WebSocket quotes and `POST /eval/ticks` both call [Engine.Process](app/stream/service/engine.go). Real symbols warm up from `/time_series`. Symbols starting with `EVAL:` receive only submitted ticks and start with no candles. An indicator comparison stays false until enough candles close.

The first tick in a later interval closes the previous candle. Empty intervals add no candles. A late WebSocket update corrects a retained close without firing an alert. The [correction window](app/stream/series.go) holds 512 candles per series or the longest required lookback, whichever is greater.

### Preventing duplicate alerts

For each rule and symbol, [the evaluator](app/rules/condition.go) fires when the whole condition changes from false to true. One [SQLite transaction](app/stream/repository/save.go) saves the alerts, candle changes and new firing state together. On restart, Pulse rebuilds its index, resubscribes to active symbols and resumes from the [saved state](app/stream/state.go).

Daily rules [save the last processed close](app/daily/repository/progress.go) alongside their alerts. News alerts use a [stable ID](app/news/item.go) derived from the rule, symbol and release ID, so a repeated poll cannot insert a duplicate.

For live quotes, `triggered_at` records arrival time. The provider timestamp identifies the minute bucket. For evaluation ticks, `triggered_at` is the supplied timestamp. `GET /users/{id}/alerts?since=…` returns alerts with `detected_at` at or after the cutoff, oldest first.

### Spending API credits

Each outbound REST request reserves one credit from a [persistent counter](app/market/repository/budget.go) capped at **610 per UTC minute** across all users. [Identical requests](app/market/service/client.go) share one fetch. Cache hits use no credits. Daily data expires at the next scheduled close, fundamentals after 24 hours and company releases after one minute. On `429`, the [client](app/market/service/request.go) marks the minute exhausted and waits for the next minute.

## Verification

Run `make check` for race tests, lint and vet. The [restart and batch tests](router/ticks_test.go) check exact firing times and rollback. The [credit test](app/market/service/scale_test.go) exercises 2,000 instruments with a simulated clock.

Pulse implements the features in [all nine levels of the Twelve Data challenge](https://github.com/twelvedata/hackathon-backend#levels). On December 12, 2026, the deployed service passed all 42 distinct [public checks](https://github.com/twelvedata/hackathon-backend/tree/main/evals), including restart recovery.

In a separate local run with a simulated WebSocket feed, 300 users and 3,000 rules, 95% of alerts were detected within 72.5 ms of quote arrival.
