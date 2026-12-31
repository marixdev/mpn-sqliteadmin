export type PanelSession = {
  site: string
  name: string
  csrf: string
  canWrite: boolean
  language: string
}

export type Operator =
  | 'eq' | 'like' | 'neq' | 'lt' | 'lte' | 'gt' | 'gte' | 'null' | 'notnull'
export type LogicalOperator = 'and' | 'or'
export type Filter = { column: string; operator: Operator; value: string }
export type Condition = { cases: (Condition | Filter)[]; logicalOperator: LogicalOperator }

export type CellKind = 'null' | 'integer' | 'real' | 'text' | 'blob'
export type Cell = { kind: CellKind; text: string; editable: boolean; truncated?: boolean }
export type TableRow = { key: string | null; values: Record<string, Cell> }
export type Change = { column: string; kind: Exclude<CellKind, 'blob'>; text: string }
