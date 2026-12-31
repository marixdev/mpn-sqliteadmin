package sqliteadmin

var english = map[string]string{
	"title": "SQLite Manager", "back": "Back to website", "loading": "Loading…",
	"tables": "Tables", "select": "Select a table", "empty": "No tables in this database",
	"viewOnly": "Read-only", "rows": "Rows", "filter": "Filter", "add": "Add filter",
	"apply": "Apply", "clear": "Clear", "column": "Column", "value": "Value", "operator": "Operator",
	"previous": "Previous", "next": "Next", "refresh": "Refresh", "limit": "Rows per page",
	"edit": "Edit", "save": "Save", "cancel": "Cancel", "delete": "Delete selected",
	"confirm": "Permanently delete the selected rows?", "noRows": "No matching rows",
	"type": "Data type", "data": "Data", "structure": "Structure", "nullValue": "NULL",
	"selectRow": "Select row", "error": "Could not open the database",
	"invalid": "Reopen the database manager from the Mini Panel website overview.",
	"key": "Primary key", "truncated": "Preview only", "requestFailed": "The request could not be completed.",
	"oversize": "The request is too large.", "invalidPage": "Invalid pagination.",
	"invalidSelection": "Invalid row selection.", "invalidChange": "This change is not available.",
	"expired": "The Panel session is unavailable. Reopen the manager.", "retry": "Try again",
	"noJS": "JavaScript is needed for interactive table management.",
}

var vietnamese = map[string]string{
	"title": "Quản lý SQLite", "back": "Về website", "loading": "Đang tải…",
	"tables": "Bảng dữ liệu", "select": "Chọn một bảng", "empty": "Cơ sở dữ liệu chưa có bảng",
	"viewOnly": "Chỉ đọc", "rows": "Bản ghi", "filter": "Bộ lọc", "add": "Thêm bộ lọc",
	"apply": "Áp dụng", "clear": "Xóa bộ lọc", "column": "Cột", "value": "Giá trị", "operator": "Toán tử",
	"previous": "Trước", "next": "Sau", "refresh": "Làm mới", "limit": "Số bản ghi mỗi trang",
	"edit": "Sửa", "save": "Lưu", "cancel": "Hủy", "delete": "Xóa đã chọn",
	"confirm": "Xóa vĩnh viễn các bản ghi đã chọn?", "noRows": "Không có bản ghi phù hợp",
	"type": "Kiểu dữ liệu", "data": "Dữ liệu", "structure": "Cấu trúc", "nullValue": "NULL",
	"selectRow": "Chọn bản ghi", "error": "Không thể mở cơ sở dữ liệu",
	"invalid": "Hãy mở lại trình quản lý cơ sở dữ liệu từ Mini Panel.",
	"key": "Khóa chính", "truncated": "Chỉ xem trước", "requestFailed": "Không thể hoàn tất yêu cầu.",
	"oversize": "Yêu cầu quá lớn.", "invalidPage": "Phân trang không hợp lệ.",
	"invalidSelection": "Bản ghi đã chọn không hợp lệ.", "invalidChange": "Không thể thực hiện thay đổi này.",
	"expired": "Phiên Panel không còn khả dụng. Hãy mở lại trình quản lý.", "retry": "Thử lại",
	"noJS": "Cần bật JavaScript để quản lý bảng dữ liệu.",
}

func labels(language string) map[string]string {
	out := make(map[string]string, len(english))
	for k, v := range english { out[k] = v }
	if language == "vi" {
		for k, v := range vietnamese { out[k] = v }
	}
	return out
}
