import type { Condition, PanelSession, TableRow, Change } from './types'

export type { TableRow } from './types'
export const MAX_LIMIT = 100
export const MAX_OFFSET = 1_000_000
export const MAX_DELETE = 50

type Success<T> = { ok: true; data: T; statusCode: number }
type Failure = { ok: false; message: string; statusCode: number }
export type APIResponse<T> = Success<T> | Failure
export type Column = { name: string; dataType: string; pk: number }
export type TableInfo = { columns: Column[]; count: number }
export type TableData = { rows: TableRow[]; tableInfo: TableInfo; hasMore: boolean }

const fail = (message: string, statusCode: number): Failure => ({ ok: false, message, statusCode })

async function request<T>(url: string, init?: RequestInit): Promise<APIResponse<T>> {
  try {
    const res = await fetch(url, {
      ...init, credentials: 'same-origin', redirect: 'error', cache: 'no-store',
      headers: { Accept: 'application/json', ...init?.headers },
      signal: AbortSignal.timeout(15000),
    })
    if (!(res.headers.get('content-type') ?? '').includes('application/json')) {
      return fail('The Panel did not return a database response. Reopen the manager from the Panel.', res.status)
    }
    const data = await res.json()
    if (!res.ok) return fail(typeof data?.message === 'string' ? data.message : 'Request failed', res.status)
    return { ok: true, data: data as T, statusCode: res.status }
  } catch {
    return fail('Cannot reach the Panel. Reopen the manager and try again.', 503)
  }
}

export function scopeFromURL(search: string): { site: string; name: string } | null {
  const p = new URLSearchParams(search)
  const site = p.get('site') ?? ''
  const name = p.get('name') ?? ''
  // Avoid treating arbitrary URLs or file paths as database IDs. The server must independently validate both IDs.
  if (!/^[a-zA-Z0-9_-]{1,64}$/.test(site) || !/^[a-z0-9][a-z0-9_]{0,31}$/.test(name)) return null
  if (p.getAll('site').length !== 1 || p.getAll('name').length !== 1) return null
  return { site, name }
}

export async function connect(scope: {site: string; name: string}): Promise<APIResponse<PanelSession>> {
  const query = new URLSearchParams(scope)
  const r = await request<PanelSession>('/databases/sqlite/session?' + query)
  if (r.ok && (!r.data || r.data.site !== scope.site || r.data.name !== scope.name ||
    typeof r.data.csrf !== 'string' || !r.data.csrf || typeof r.data.canWrite !== 'boolean' ||
    typeof r.data.language !== 'string')) return fail('Invalid Panel session response', 502)
  return r
}

export class API {
  constructor(readonly session: PanelSession) {}
  private command<T>(command: string, params: object): Promise<APIResponse<T>> {
    const body = new URLSearchParams({
      site: this.session.site, name: this.session.name, csrf: this.session.csrf,
      command, params: JSON.stringify(params),
    })
    if (new TextEncoder().encode(body.toString()).length > 65536) {
      return Promise.resolve(fail('Request is too large', 400))
    }
    return request<T>('/databases/sqlite/api', {
      method: 'POST', body,
      headers: {'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8'},
    })
  }
  fetchTables() {
    return this.command<{tables: string[]}>('ListTables', {})
  }
  fetchTableData(tableName: string, condition: Condition, limit: number, offset: number) {
    if (!Number.isInteger(limit) || limit < 1 || limit > MAX_LIMIT || !Number.isInteger(offset) || offset < 0 || offset > MAX_OFFSET) {
      return Promise.resolve(fail('Invalid pagination', 400) as APIResponse<TableData>)
    }
    return this.command<TableData>('GetTable', {tableName, condition, limit, offset})
  }
  updateRow(tableName: string, key: string, changes: Change[]) {
    if (!this.session.canWrite || !key || changes.length === 0 || changes.length > 20 ||
      changes.some(c => new TextEncoder().encode(c.text).length > 4096)) {
      return Promise.resolve(fail('This change is not available', 400) as APIResponse<{status: string}>)
    }
    return this.command<{status: string}>('UpdateRow', {tableName, key, changes})
  }
  deleteRows(tableName: string, keys: string[]) {
    if (!this.session.canWrite || keys.length === 0 || keys.length > MAX_DELETE ||
      new Set(keys).size !== keys.length || keys.some(k => !k)) {
      return Promise.resolve(fail('Invalid row selection', 400) as APIResponse<{rowsAffected: number}>)
    }
    return this.command<{rowsAffected: number}>('DeleteRows', {tableName, keys})
  }
}
