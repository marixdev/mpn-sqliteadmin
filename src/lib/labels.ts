const en = {
  title: 'SQLite Manager', back: 'Back to Mini Panel', loading: 'Loading…',
  tables: 'Tables', select: 'Select a table', empty: 'No tables in this database',
  viewOnly: 'Read-only', rows: 'Rows', filter: 'Filter', add: 'Add filter',
  apply: 'Apply', clear: 'Clear', column: 'Column', value: 'Value', operator: 'Operator',
  previous: 'Previous', next: 'Next', refresh: 'Refresh', limit: 'Rows per page',
  edit: 'Edit', save: 'Save', cancel: 'Cancel', delete: 'Delete selected',
  confirm: 'Permanently delete the selected rows?', noRows: 'No matching rows',
  type: 'Data type', data: 'Data', structure: 'Structure', nullValue: 'NULL',
  selectRow: 'Select row', error: 'Could not open the database',
  invalid: 'Open the database manager from the Mini Panel website overview.',
  theme: 'Toggle theme', key: 'Primary key', truncated: 'Preview only',
} as const
type Labels = { [K in keyof typeof en]: string }
const vi: Labels = {
  title: 'Quản lý SQLite', back: 'Về Mini Panel', loading: 'Đang tải…',
  tables: 'Bảng dữ liệu', select: 'Chọn một bảng', empty: 'Cơ sở dữ liệu chưa có bảng',
  viewOnly: 'Chỉ đọc', rows: 'Bản ghi', filter: 'Bộ lọc', add: 'Thêm bộ lọc',
  apply: 'Áp dụng', clear: 'Xóa bộ lọc', column: 'Cột', value: 'Giá trị', operator: 'Toán tử',
  previous: 'Trước', next: 'Sau', refresh: 'Làm mới', limit: 'Số bản ghi mỗi trang',
  edit: 'Sửa', save: 'Lưu', cancel: 'Hủy', delete: 'Xóa đã chọn',
  confirm: 'Xóa vĩnh viễn các bản ghi đã chọn?', noRows: 'Không có bản ghi phù hợp',
  type: 'Kiểu dữ liệu', data: 'Dữ liệu', structure: 'Cấu trúc', nullValue: 'NULL',
  selectRow: 'Chọn bản ghi', error: 'Không thể mở cơ sở dữ liệu',
  invalid: 'Hãy mở trình quản lý cơ sở dữ liệu từ Mini Panel.',
  theme: 'Đổi giao diện', key: 'Khóa chính', truncated: 'Chỉ xem trước',
}
export function labels(language: string): Labels { return language === 'vi' ? vi : en }
export type { Labels }
