# Mini Panel SQLite Manager

An embedded, lightweight SQLite database management interface for [Mini Panel](https://github.com/marixdev/mini-panel). It is an independent MIT-licensed project derived from [SQLiteAdmin UI](https://github.com/joelseq/sqliteadmin-ui) by Joel Sequeira.

## Project status

**Development preview.** This repository contains the browser UI and its Mini Panel API contract. It is not a standalone database server. Production use requires the corresponding Mini Panel backend adapter, authorization and security tests. The original SQLiteAdmin Go HTTP server is intentionally **not** included or used.

## Architecture

- A single static Svelte/Vite build served by Mini Panel; no Node.js, PHP, extra service, or database port on the VPS.
- Uses the existing Mini Panel session cookie and CSRF protection; no separate login, externally supplied endpoint, username or password.
- Database access is delegated to the existing per-website SQLite worker under the website's Linux account.
- No analytics, CDN, external fonts or external API calls at runtime.
- Database creation, removal, backups and restoration remain in the main Panel.
- Browser controls are not a security boundary. The server must enforce authorization, validation and limits independently.

## Development

Requires Node.js 22+ and pnpm. Run:

```sh
pnpm install --frozen-lockfile
pnpm check
pnpm test
pnpm build
```

Optional browser smoke tests use a local mocked Panel API: `pnpm exec playwright install chromium && pnpm test:browser` after building. CI exercises the editing/deletion UI at desktop and mobile widths.

The static bundle is in `dist/`. Mini Panel will serve it at `/static/sqliteadmin/` and open the management route with the existing website and database ID. See [API contract](docs/api.md).

## Roadmap

- [x] Import upstream UI and preserve MIT license.
- [x] Replace external authentication/API endpoint with a same-origin Mini Panel client.
- [x] Build self-contained static assets and remove upstream analytics.
- [x] Adapt the theme and responsive layout.
- [ ] Implement and validate the corresponding Go API in Mini Panel.
- [ ] Complete the 14-language Panel catalogs.
- [ ] Add table creation/alteration, row insertion, typed import/export and audit/2FA integration.
- [ ] Benchmark Alpine, Debian and EL at 256/512 MiB on AMD64 and ARM64.

## License and attribution

MIT. See [LICENSE](LICENSE) for the original copyright notice and permission terms. Upstream frontend: [joelseq/sqliteadmin-ui](https://github.com/joelseq/sqliteadmin-ui), tree `ac9ed2aafc0740eba2198dadf673cf175ea12ef2`. The upstream [sqliteadmin-go](https://github.com/joelseq/sqliteadmin-go) informed the evaluation, but its database server is not imported.
