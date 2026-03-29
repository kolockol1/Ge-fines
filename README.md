# Ge-fines — Telegram notifier for published fines (police.ge)

Long-running Go service that periodically loads the [Georgian police published penalties](https://police.ge/protocol/index.php?lang=en) page, parses the HTML with configurable CSS selectors, and sends **Telegram** messages when **new** rows appear compared to the last run.

The live site’s HTML and form fields can change; this bot is **configuration-driven** so you can match whatever the portal does today (GET query string or POST body) without code changes.

## Quick start (local)

1. Create a bot with [@BotFather](https://t.me/BotFather), copy the token.
2. Start a chat with your bot and obtain your numeric chat id (e.g. [@userinfobot](https://t.me/userinfobot) or `getUpdates` in the Bot API).
3. Open the police site in a browser, run a search for your plate, then **DevTools → Network**: note the exact **URL**, **method** (GET/POST), and **form fields** or query parameters.
4. In **Elements**, pick a CSS selector that matches **one row per fine** (e.g. `table.results tbody tr`). Optionally set `POLICE_FINE_ID_SELECTOR` to a stable cell (protocol number) inside each row.

```bash
export TELEGRAM_BOT_TOKEN="..."
export TELEGRAM_CHAT_ID="123456789"
export CAR_PLATE="AB123CD"

# Required: selector for each fine row (inspect the results table)
export POLICE_FINE_LIST_SELECTOR='table.some-class tbody tr'

# GET example (adjust parameter name to match Network tab)
export POLICE_REQUEST_METHOD=GET
export POLICE_URL_TEMPLATE='https://police.ge/protocol/index.php?lang=en&YOUR_PARAM={plate_raw}'

# POST example (adjust field names; {plate} is URL-encoded, {plate_raw} is literal)
# export POLICE_REQUEST_METHOD=POST
# export POLICE_URL_TEMPLATE='https://police.ge/protocol/index.php?lang=en'
# export POLICE_POST_BODY='field1=value&plate={plate_raw}&lang=en'

go run ./cmd/ge-fines-bot
```

On the **first** successful run, existing rows are recorded and **no messages** are sent (`SEED_KNOWN_ON_START`, default `true`). After that, only **new** IDs trigger Telegram notifications.

## Environment variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TELEGRAM_BOT_TOKEN` | yes | Bot token from BotFather |
| `TELEGRAM_CHAT_ID` | yes | Your user id, group id, or `@channelusername` |
| `CAR_PLATE` | yes | Plate / search string as on the site |
| `POLICE_FINE_LIST_SELECTOR` | yes | CSS selector for each fine row/block |
| `POLICE_FINE_ID_SELECTOR` | no | Selector **inside** each row for a stable id (recommended) |
| `POLICE_FINE_TEXT_SELECTOR` | no | Selector for the text snippet in the message |
| `POLICE_REQUEST_METHOD` | no | `GET` (default) or `POST` |
| `POLICE_URL_TEMPLATE` | no | URL; use `{plate}` (encoded) or `{plate_raw}` |
| `POLICE_POST_BODY` / `POLICE_FORM_EXTRA_BODY` | no | `application/x-www-form-urlencoded` body for POST |
| `POLICE_FORM_EXTRA` | no | Extra fields: `key=val&key2=val2` (values may use `{plate}` / `{plate_raw}`) |
| `POLL_INTERVAL` | no | Default `1h` |
| `HTTP_TIMEOUT` | no | Default `45s` |
| `HTTP_USER_AGENT` | no | Sent with police request |
| `HTTP_TLS_INSECURE_SKIP_VERIFY` | no | `true` only for debugging TLS issues (insecure) |
| `STATE_FILE` | no | Path to JSON state; default `data/state.json` |
| `SEED_KNOWN_ON_START` | no | Default `true`: first run records current rows without notifying |

## Docker

```bash
docker build -t ge-fines-bot .
docker run --rm -v "$(pwd)/data:/app/data" --env-file .env ge-fines-bot
```

## AWS

Typical options:

- **ECS Fargate** (or EC2): one task/service, always-on, **persistent volume** for `/app/data` (EFS mount or EC2 host volume) so `state.json` survives restarts.
- **Secrets**: store `TELEGRAM_BOT_TOKEN` in **Secrets Manager** or **SSM Parameter Store**, inject as environment variables in the task definition.

The process is a single long-running binary; no inbound ports are required (only outbound HTTPS to `police.ge` and `api.telegram.org`).

## Legal and stability

- Respect the site’s terms of use and rate limits; keep `POLL_INTERVAL` reasonable.
- If the portal changes markup, update the CSS selectors (and possibly URL/body) in configuration.
