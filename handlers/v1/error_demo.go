package v1

import (
	"fmt"
	"net/http"
)

// ErrorDemoHandler để test các loại lỗi khác nhau
type ErrorDemoHandler struct{}

func NewErrorDemoHandler() *ErrorDemoHandler {
	return &ErrorDemoHandler{}
}

// DemoValidationError - Demo lỗi validation
func (h *ErrorDemoHandler) DemoValidationError(w http.ResponseWriter, r *http.Request) {
	ShowValidationError(w, r, "Dữ liệu không hợp lệ: Số dư phải lớn hơn 0")
}

// DemoAccountCreationError - Demo lỗi tạo tài khoản
func (h *ErrorDemoHandler) DemoAccountCreationError(w http.ResponseWriter, r *http.Request) {
	// Simulate lỗi giới hạn tài khoản
	err := fmt.Errorf("pq: Error: Individual customer can only open a maximum of 2 credit accounts.")
	ShowAccountCreationError(w, r, err)
}

// DemoNotFoundError - Demo lỗi không tìm thấy
func (h *ErrorDemoHandler) DemoNotFoundError(w http.ResponseWriter, r *http.Request) {
	ShowNotFoundError(w, r, "tài khoản")
}

// DemoInternalServerError - Demo lỗi server
func (h *ErrorDemoHandler) DemoInternalServerError(w http.ResponseWriter, r *http.Request) {
	err := fmt.Errorf("database connection failed: connection timeout")
	ShowInternalServerError(w, r, err)
}

// DemoCustomError - Demo lỗi tùy chỉnh
func (h *ErrorDemoHandler) DemoCustomError(w http.ResponseWriter, r *http.Request) {
	ShowErrorPage(w, r,
		"Lỗi nghiệp vụ",
		"Không thể thực hiện giao dịch",
		"Tài khoản không đủ số dư để thực hiện giao dịch này",
		http.StatusBadRequest)
}
