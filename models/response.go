package models

// ErrorResponse định nghĩa cấu trúc khi API trả về lỗi
type ErrorResponse struct {
	Error string `json:"error" example:"Không tìm thấy dữ liệu"`
}

// SuccessResponse định nghĩa cấu trúc khi thành công
type SuccessResponse struct {
	Message string `json:"message" example:"Thao tác thành công"`
}