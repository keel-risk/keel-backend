# Rate limit, error responses and the proxy in front of the API, production

**Date:** 7 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Al changed the host and read its configuration; Claude made the
requests and wrote this file.
**For:** SOW 2, Deliverable 3, Week 4: rate limits and error handling on the public API that the
feed, the stream and the keel-mcp tools read.

## 1. The proxy (Al, on the host)

On 7 December 2026 about 19:00 UTC Al changed the `location /` block of `api.keels.app` in
`/etc/nginx/sites-enabled/keels.app`, ran `nginx -t` and reloaded nginx:

| Directive | Before | After | Why |
|---|---|---|---|
| `proxy_read_timeout` | `60s` | **`65s`** | past the API's own 60 s `WriteTimeout` (`internal/api` `Serve`), so a slow response ends with the API's own error rather than a 504 from nginx that loses the reason |
| `proxy_http_version` | absent (nginx's default, HTTP/1.0) | **`1.1`** | HTTP/1.1 to the upstream, which the SSE stream is written for |

Nothing else in the block changed. `raw/nginx-T-keels.txt` is the part of `nginx -T` (the
configuration nginx actually loaded) that belongs to `api.keels.app`: one server block, one
`location /`, both directives present. `nginx -t` reported no `conflicting server name`. The host
serves other domains too; their blocks are not this file's subject and are left out.

After the reload the stream answered through Cloudflare and nginx with `: connected` and a
heartbeat every 30 s, and stayed open until the client's own 75 s limit (curl exit 28). That shows
the stream is healthy after the change. It does not test the 65 s read timeout itself, because the
30 s heartbeat keeps the connection busy under either setting.

The host's block still differs from `scripts/deploy/nginx-keel.conf` in ways this change did not
touch: `proxy_connect_timeout` is 60 s (the file has 5 s), `X-Forwarded-For` is
`$http_cf_connecting_ip` (the file has `$proxy_add_x_forwarded_for`), and the file's four security
headers, `http2` and the port 80 block are absent. Which of the two is right is Al's.

## 2. The rate limit (Claude, from Jakarta, through Cloudflare)

100 sequential `GET /v1/health` from one address, starting 19:20:24 UTC
(`raw/rate-limit-status-codes.txt`, one status per line):

| | |
|---|---:|
| 200 | 45 |
| 429 | 55 |
| First 429 | request 37 |

The limit is `rate=60r/m` with `burst=30` keyed on `CF-Connecting-IP` (the host's `map`). 30 of
burst plus the tokens that refilled during the run is about 36 requests, so a first refusal at the
37th is the configured limit, not something stricter in front of it.

A refused request (`raw/rate-limited.headers.txt`, `raw/rate-limited.body.json`):

```
HTTP/2 429
content-type: application/json
retry-after: 60

{"error":{"code":"RATE_LIMITED","message":"The limit of 60 requests per minute was exceeded."}}
```

That is the contract's `Error` shape with code `RATE_LIMITED`. nginx writes it, not the API, so
it carries no `x-keel-methodology-version` header.

## 3. Error responses (Claude, 19:21 UTC)

`raw/error-handling.txt`, one request each, body and status as sent:

| Request | Status | `error.code` |
|---|---:|---|
| `/v1/asset/not-an-asset/depth` | 400 | `INVALID_ASSET_ID` |
| `/v1/asset/ABC:GA5ZSEJ.../depth` (well formed, not monitored) | 404 | `ASSET_NOT_MONITORED` |
| `/v1/asset/USTRY:.../depth?ledger=1` | 404 | `LEDGER_NOT_AVAILABLE`, with `detail.ledger` |
| `/v1/asset/USTRY:.../history?from=65864547&to=65000000` | 400 | `INVALID_RANGE`, "to must not be below from." |
| `/v1/feed.atom?kind=bogus` | 400 | `INVALID_RANGE`, naming the three kinds |
| `/v1/no-such-path`, and `/v1/asset/{id}` with no suffix | 404 | `ASSET_NOT_MONITORED`, "No such endpoint. See GET /v1/health." |

Every error is the contract's `Error` object with a code from its enum. Two codes were not
reached: `HISTORICAL_UNAVAILABLE` (history is available on production) and `INTERNAL` (no request
can cause one on purpose).

**One finding for Al.** An unknown path answers `ASSET_NOT_MONITORED` (`internal/api/api.go`,
the router's fallback), because the enum has no not-found code. The message is right and the
code is not: a client branching on the code would read a mistyped path as an unmonitored asset.
Adding a code is a contract change under DEC-003, so it is noted here and not made.

## SHA-256

```
160cac9e158459567ef3fe2763c31f1d34a6d261e1273693c0ffd4848f0696e0  raw/nginx-T-keels.txt
af2f3af4cd3b4067259c3f2e2c291cd178757559b2aa7f4e093023aee2210e25  raw/rate-limit-status-codes.txt
7109088964fa54f8d62cd219408c06e68889c15e3e8af840c46a4f97058adb20  raw/rate-limit-started-at.txt
65d8b50c41f9d68e963fd9add9f9e8225bd38fb689df929ea2fbcb9e36847ce8  raw/rate-limited.headers.txt
d2230597a7ff90882d64765dd906637b3a834803f5ffc650c1dce3c1a86a9c3c  raw/rate-limited.body.json
4d9afe5a880830fa9c1fd42ea8dfa2c79f9e381757c66a9c8d88c0f202401d04  raw/error-handling.txt
```
