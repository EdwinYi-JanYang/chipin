# chipin

Split shared expenses with friends, roommates, and travel groups — without the spreadsheet.

> Status: early. Nothing shipped yet.

## Idea

A rebuild of Splitwise, focused on:

- **Groups** — a trip, a household, a night out.
- **Expenses** — who paid, who it was for, how to split it (equally, by shares, by amount, by percentage).
- **Balances** — per group and per person, always showing who owes whom.
- **Settle up** — record a payment and clear the debt.
- **Simplify debts** — collapse a web of transfers into the fewest payments.

## Self-hosting

Everything runs from one Compose project in `deploy/`:

```sh
cd deploy
cp .env.example .env
cp .env.api.example .env.api
cp .env.web.example .env.web
# fill in POSTGRES_PASSWORD, GOOGLE_CLIENT_ID/SECRET, PUBLIC_APP_ORIGIN and SESSION_COOKIE_SECRET
docker compose up -d --build
```

Compose starts Postgres and Redis, runs the goose migration once, then the Go API and the web
app behind Caddy. Add `--profile public` to attach a Cloudflare Tunnel
(`CLOUDFLARE_TUNNEL_TOKEN` in `.env`). See [deploy/README.md](deploy/README.md) for the Google
OAuth client, the environment files, backups, upgrades, and the MCP endpoint.

## License

Private for now.
