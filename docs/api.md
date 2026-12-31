# Mini Panel SQLite Manager API (proposed v1)

This contract is for the new Mini Panel adapter, not the upstream SQLiteAdmin service. It is not yet implemented in the production Panel. All requests are same-origin, with the existing Panel session cookie. Do not expose these handlers on a new port.

## Bootstrap

GET /databases/sqlite/session?site=SITE&name=ID

Authenticated JSON response:
```json
{"site":"blog","name":"example","csrf":"SESSION_CSRF","canWrite":true,"language":"en"}
```

Server must validate site and database IDs, installed SQLite service, resource profile, permissions and file identity. No path is supplied by the browser. Return 401/403/404 on failure. Use Cache-Control: no-store.

## Operations

POST /databases/sqlite/api with application/x-www-form-urlencoded fields:

- site, name, csrf
- command: ListTables, GetTable, UpdateRow, DeleteRows
- params: JSON object

Every operation checks the current session, scoped site role, CSRF, origin, service availability, resource profile and current file identity. Writes additionally require the write role and applicable 2FA policy. Do not expose SQL or paths to the client. Preserve the site worker UID boundary. Log only operation metadata, never cell contents or tokens. Avoid returning raw SQLite errors.

ListTables params: {}. Response: {"tables":["items"]}.

GetTable params: {"tableName":"items","condition":{"cases":[],"logicalOperator":"and"},"limit":50,"offset":0}. Response:
```json
{"rows":[{"key":"opaque-version-token","values":{"id":{"kind":"integer","text":"9007199254740993","editable":false},"value":{"kind":"text","text":"hello","editable":true}}}],"tableInfo":{"columns":[{"name":"id","dataType":"INTEGER","pk":1},{"name":"value","dataType":"TEXT","pk":0}],"count":1},"hasMore":false}
```
Rows without a stable identity have key=null and are read-only. Opaque keys must be bound to the specific session, site, database/table, entry identity and current version. They are not SQL expressions, raw row IDs, or client-authorized writes. Keep SQLite integers and reals encoded as strings; BLOBs and clipped values are preview-only.

UpdateRow params: {"tableName":"items","key":"opaque-version-token","changes":[{"column":"value","kind":"text","text":"new value"}]}. Return {"status":"ok"}. Backend uses a transaction and checks affected-row count; reject stale versions with 409.

DeleteRows params: {"tableName":"items","keys":["opaque-version-token"]}. Return {"rowsAffected":1}. Backend must validate every key and perform all-or-nothing transaction; reject duplicates, stale or foreign keys. UI confirmation is not authorization.

Server limits: 1–100 rows per page; bounded offset (max 1,000,000); at most 12 filters, supported operators eq/neq/like/lt/lte/gt/gte/null/notnull, logical and/or, bounded depth (3), validated real table and column identifiers, bound parameter values only. 50 row keys maximum per deletion; 4096 UTF-8 bytes per editable cell; bound schema, per-response bytes, query execution deadlines, request body (e.g. 64 KiB), concurrency, connections and resource use. Use read-only database opens for browsing. Do not allow arbitrary SQL, ATTACH, extensions, or arbitrary files.

Error response: {"message":"localized safe message"} with the appropriate HTTP code. Frontend handles errors and expired session without redirecting to an untrusted origin.
