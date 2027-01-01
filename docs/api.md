# Mini Panel SQLite Manager API (RC2 candidate v1)

This contract is for the new Mini Panel adapter, not the upstream SQLiteAdmin service. It is implemented in the RC2 development candidate, not yet a stable release. All requests are same-origin, with the existing Panel session cookie. Do not expose these handlers on a new port.

## Bootstrap

GET /databases/sqlite/session?site=SITE&name=ID

Authenticated JSON response:
```json
{"site":"blog","name":"example","csrf":"SESSION_CSRF","canWrite":true,"language":"en"}
```

Server must validate site and database IDs, installed SQLite service, resource profile, permissions and file identity. No path is supplied by the browser. The existing Panel session/login and authorization middleware rejects unauthorized requests. Use Cache-Control: no-store.

## Operations

POST /databases/sqlite/api is read-only (ListTables, GetTable). Mutations use standard HTML form POSTs to /databases/sqlite/update-row and /databases/sqlite/delete-rows, respectively, to support the existing action 2FA challenge. All three routes accept application/x-www-form-urlencoded fields:

- site, name, csrf
- command: ListTables, GetTable, UpdateRow, DeleteRows
- params: JSON object

Every operation checks the current session, scoped site role, CSRF, origin, service availability, resource profile and current file identity. Writes additionally require the write role and applicable 2FA policy. Do not expose SQL or paths to the client. Preserve the site worker UID boundary. Log only operation metadata, never cell contents or tokens. Avoid returning raw SQLite errors.

ListTables params: {}. Response: {"tables":["items"]}.

GetTable params: {"tableName":"items","condition":{"cases":[],"logicalOperator":"and"},"limit":50,"offset":0}. Response:
```json
{"rows":[{"key":"opaque-version-token","values":{"id":{"kind":"integer","text":"9007199254740993","editable":false},"value":{"kind":"text","text":"hello","editable":true}}}],"tableInfo":{"columns":[{"name":"id","dataType":"INTEGER","pk":1},{"name":"value","dataType":"TEXT","pk":0}],"count":1},"hasMore":false}
```
Rows without a stable identity have key=null and are read-only. Opaque keys must be bound to the specific session, site, database/table, entry identity and current version. They are not SQL expressions, raw row IDs, or client-authorized writes. Keep SQLite integers and reals encoded as strings; BLOBs and clipped values are preview-only. Rows containing incomplete values or unsupported schemas have no writable key. The worker may return fewer rows than requested because of the serialized response limit; advance by the number actually returned.

UpdateRow params: {"tableName":"items","key":"opaque-version-token","changes":[{"column":"value","kind":"text","text":"new value"}]}. After successful validation and write, redirect back to the same table (HTTP 303); the site worker returns {"status":"ok"}. Backend uses a transaction and checks affected-row count; reject stale versions with a safe Panel notice.

DeleteRows params: {"tableName":"items","keys":["opaque-version-token"]}. After successful validation and write, redirect back to the same table (HTTP 303); the site worker returns {"rowsAffected":1}. Backend must validate every key and perform all-or-nothing transaction; reject duplicates, stale or foreign keys. UI confirmation is not authorization.

Server limits: 1–100 rows per page; bounded offset (max 1,000,000); at most 12 filters, supported operators eq/neq/like/lt/lte/gt/gte/null/notnull, logical and/or, flat conditions, validated real table and column identifiers, bound parameter values only. 50 row keys maximum per deletion; 4096 UTF-8 bytes per editable cell; bound schema, per-response bytes, query execution deadlines, request body (e.g. 64 KiB), concurrency, connections and resource use. Use read-only database opens for browsing. Do not allow arbitrary SQL, ATTACH, extensions, or arbitrary files.

Read error response: {"message":"localized safe message"} with the appropriate HTTP code. Writes use the Panel result/2FA pages. Frontend handles errors and expired session without redirecting to an untrusted origin.


## Advanced operations (RC2 candidate)

ListTables returns an authenticated database schemaKey; GetTable returns tableInfo.schemaKey and canAlter for complete ordinary tables. All advanced writes require the appropriate key. The form routes are /databases/sqlite/schema (CreateTable, RenameTable, AddColumn, RenameColumn), /databases/sqlite/drop-schema (DropColumn, DropTable, exact name confirmation), and /databases/sqlite/insert-rows (InsertRows). The server checks the command against the route, session, site role and current schema version. CreateTable uses the ListTables key; others use the selected table key.

CreateTable accepts tableName and definitions (name, type, primary, notNull, unique, optional typed default). AddColumn accepts one definition (no primary/unique). RenameTable/RenameColumn accept newName and, for columns, columnName. DropColumn and DropTable accept confirm equal to the exact name. InsertRows accepts records: arrays of typed column/kind/text values; omitted columns use defaults. The backend permits no raw SQL or path input, no arbitrary table rebuilds, and all inserts roll back if one fails.

ExportRows is a read command using the current filter, limit and offset; it returns a portable mpn-sqlite-v1 document (table, columns, rows, offset, nextOffset, hasMore). Each record contains column/kind/text entries; JSON preserves int64 strings, real values, NULL, and BLOB hex. The browser downloads a page and can continue at nextOffset. Import uses the same rows array and a selected target table; maximum 100 records and a 64 KiB encoded form. Export is bounded to roughly 18 KiB of record payload; unsupported oversized values fail rather than truncate. This is data transfer, not a replacement for signed full-database backup/restore.

CSV and SQL are client-side data formats over the same bounded typed protocol. The client parses CSV headers/quoted fields and SQL literal INSERT statements, validates names against the selected table, and submits typed records to InsertRows. The server never accepts SQL text or a filesystem path. SQL export is data-only and requires the target schema to exist. The CSV format uses unquoted empty fields for NULL and quoted empty fields for empty text; quoted strings, unquoted numbers and unquoted X'hex' literals preserve the intended types. CSV is raw data, so spreadsheet formula interpretation is not prevented; use a text viewer or JSON/SQL. No new endpoints or runtime dependencies.
