# Mini Panel SQLite Manager

Native Go HTML templates and lightweight, framework-free JavaScript for [Mini Panel](https://github.com/marixdev/mini-panel).

This independent MIT-licensed project originated as an adaptation of [SQLiteAdmin UI](https://github.com/joelseq/sqliteadmin-ui) by Joel Sequeira. Its original Svelte/TypeScript toolchain has been replaced with the same native `html/template` architecture used by Mini Panel.

## Project status

**Development preview.** This repository contains native HTML, CSS, JavaScript and the Mini Panel API contract. The authenticated site-worker adapter is implemented in the Mini Panel RC2 development branch (not a stable release). The included Go HTTP fixture is exclusively for tests, not an installable database server.

## Architecture

- Compile the Go package into Mini Panel; templates and two static assets are embedded via `go:embed`.
- No Svelte, TypeScript, npm, Node.js, PHP, additional HTTP server, database port or frontend build step.
- Use the existing Panel shell, theme variables and authentication. No separate login, arbitrary endpoint or password.
- Database access remains delegated to the existing per-website SQLite worker.
- No external fonts, analytics, CDN or runtime third-party requests.
- Database creation, removal, backups and restoration remain in the main Panel.
- The browser is not a security boundary. The parent Go server must enforce authorization, validation and limits independently.

## Integration

Import `github.com/marixdev/mpn-sqliteadmin` in Mini Panel. Parse the exported `Fragment` into the existing template set, render `sqliteadmin-head` from the standard head and `sqliteadmin-content` with the view returned by `NewPage` after authorization. Mount the embedded `Assets()` on the same listener under `/static/sqliteadmin/`; the parent keeps its security headers and route permissions.

```go
import ui "github.com/marixdev/mpn-sqliteadmin"

// After checking the Panel session, site role and database ownership:
page, err := ui.NewPage(site, databaseID, language, panelLabels)
// Use page as the view model for the shared template fragment.
```

The template includes English and Vietnamese defaults; the parent can provide other translations from its existing locale catalogs. See [API contract](docs/api.md).

## Development

Requires Go 1.23 or newer. No Node.js or asset compilation.

```sh
go test ./...
go vet ./...
go build ./...
```

Optional browser tests use Python Playwright on a local mocked Go fixture. They do not access a real database. CI exercises mobile and desktop widths, typed edits, confirmed deletions, read-only access and safe rendering.

## Roadmap

- [x] Import upstream UI and preserve MIT license.
- [x] Remove external authentication, analytics and endpoints.
- [x] Replace Svelte/TypeScript with native HTML templates, CSS and plain JavaScript.
- [x] Embed template and static assets in the Go package.
- [x] Implement the Go API adapter in the Mini Panel RC2 candidate; validate real SQLite operations and access rules in CI.
- [x] Complete all 14 locale catalogs through the parent Panel.
- [x] Create/rename/drop tables, add/rename/drop columns, insert rows and import/export typed JSON. Existing RC2 form routes use action 2FA and root-helper auditing.
- [ ] Unrestricted schema rebuilds or in-place column-type conversion are intentionally excluded.
- [ ] Benchmark Alpine, Debian and EL at 256/512 MiB on AMD64 and ARM64.

## License and attribution

MIT. See [LICENSE](LICENSE) for original copyright and permission terms. Upstream frontend: [joelseq/sqliteadmin-ui](https://github.com/joelseq/sqliteadmin-ui), tree `ac9ed2aafc0740eba2198dadf673cf175ea12ef2`. The prior imported frontend is retained in Git history. The upstream [sqliteadmin-go](https://github.com/joelseq/sqliteadmin-go) HTTP server is intentionally not used.
