package v1

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
)

// ErrorData chứa thông tin để hiển thị trang lỗi
type ErrorData struct {
	Title       string
	Message     string
	Details     string
	ErrorCode   string
	BackURL     string
	RetryURL    string
	Suggestions []string
}

// ShowErrorPage hiển thị trang lỗi đẹp mắt
func ShowErrorPage(w http.ResponseWriter, r *http.Request, title, message, details string, statusCode int) {
	// Tạo suggestions dựa trên loại lỗi
	suggestions := generateSuggestions(message, details)

	// Tạo back URL từ referer hoặc mặc định
	backURL := r.Header.Get("Referer")
	if backURL == "" {
		backURL = "/accounts"
	}

	// Tạo retry URL (thường là URL hiện tại)
	retryURL := r.URL.Path

	errorData := ErrorData{
		Title:       title,
		Message:     message,
		Details:     details,
		ErrorCode:   fmt.Sprintf("ERR_%d_%d", statusCode, time.Now().Unix()%10000),
		BackURL:     backURL,
		RetryURL:    retryURL,
		Suggestions: suggestions,
	}

	// Parse template
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		// Fallback nếu không parse được template
		http.Error(w, "Lỗi template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set status code
	w.WriteHeader(statusCode)

	// Execute template
	if err := tmpl.ExecuteTemplate(w, "error", errorData); err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// generateSuggestions tạo gợi ý khắc phục dựa trên loại lỗi
func generateSuggestions(message, details string) []string {
	var suggestions []string

	// Kiểm tra các loại lỗi phổ biến
	messageLower := strings.ToLower(message)
	detailsLower := strings.ToLower(details)

	// Lỗi foreign key constraint
	if strings.Contains(detailsLower, "foreign key constraint") {
		suggestions = append(suggestions, "Kiểm tra lại thông tin chi nhánh, khách hàng hoặc nhân viên")
		suggestions = append(suggestions, "Đảm bảo các ID được chọn tồn tại trong hệ thống")
		suggestions = append(suggestions, "Thử chọn lại từ danh sách có sẵn")
	}

	// Lỗi giới hạn tài khoản
	if strings.Contains(messageLower, "maximum") && strings.Contains(messageLower, "account") {
		suggestions = append(suggestions, "Khách hàng cá nhân chỉ được mở tối đa 2 tài khoản tín dụng")
		suggestions = append(suggestions, "Khách hàng cá nhân chỉ được mở tối đa 3 tài khoản gửi tiền")
		suggestions = append(suggestions, "Khách hàng tổ chức chỉ được mở 1 tài khoản tiết kiệm và 1 tài khoản vay")
		suggestions = append(suggestions, "Kiểm tra các tài khoản hiện có của khách hàng")
	}

	// Lỗi validation
	if strings.Contains(messageLower, "validation") || strings.Contains(messageLower, "required") {
		suggestions = append(suggestions, "Điền đầy đủ các trường bắt buộc")
		suggestions = append(suggestions, "Kiểm tra định dạng dữ liệu nhập vào")
		suggestions = append(suggestions, "Đảm bảo các giá trị nằm trong phạm vi cho phép")
	}

	// Lỗi value too long
	if strings.Contains(detailsLower, "value too long for type character varying") {
		suggestions = append(suggestions, "Kiểm tra độ dài các trường dữ liệu")
		suggestions = append(suggestions, "TransactionID: tối đa 20 ký tự")
		suggestions = append(suggestions, "AccountID: tối đa 20 ký tự")
		suggestions = append(suggestions, "EmployeeID: tối đa 10 ký tự")
		suggestions = append(suggestions, "Mô tả: tối đa 1000 ký tự")
	}

	// Lỗi số dư
	if strings.Contains(messageLower, "balance") || strings.Contains(messageLower, "số dư") {
		suggestions = append(suggestions, "Kiểm tra số dư tối thiểu cho loại tài khoản")
		suggestions = append(suggestions, "Đảm bảo số dư không âm")
		suggestions = append(suggestions, "Kiểm tra hạn mức tín dụng cho tài khoản tín dụng/vay")
	}

	// Lỗi database
	if strings.Contains(detailsLower, "database") || strings.Contains(detailsLower, "connection") {
		suggestions = append(suggestions, "Kiểm tra kết nối cơ sở dữ liệu")
		suggestions = append(suggestions, "Thử lại sau vài phút")
		suggestions = append(suggestions, "Liên hệ quản trị viên hệ thống")
	}

	// Lỗi chung
	if len(suggestions) == 0 {
		suggestions = append(suggestions, "Kiểm tra lại thông tin đã nhập")
		suggestions = append(suggestions, "Thử lại sau vài phút")
		suggestions = append(suggestions, "Liên hệ hỗ trợ nếu lỗi vẫn tiếp tục")
	}

	return suggestions
}

// ShowAccountCreationError hiển thị lỗi tạo tài khoản với thông tin chi tiết
func ShowAccountCreationError(w http.ResponseWriter, r *http.Request, err error) {
	title := "Lỗi tạo tài khoản"
	message := "Không thể tạo tài khoản mới"
	details := err.Error()

	// Phân tích lỗi để đưa ra thông báo phù hợp
	if strings.Contains(details, "Individual customer can only open a maximum of 2 credit accounts") {
		message = "Khách hàng cá nhân chỉ được mở tối đa 2 tài khoản tín dụng"
		details = "Ràng buộc nghiệp vụ: Khách hàng cá nhân không thể mở thêm tài khoản tín dụng"
	} else if strings.Contains(details, "Individual customer can only open a maximum of 3 debit accounts") {
		message = "Khách hàng cá nhân chỉ được mở tối đa 3 tài khoản ghi nợ"
		details = "Ràng buộc nghiệp vụ: Khách hàng cá nhân không thể mở thêm tài khoản ghi nợ"
	} else if strings.Contains(details, "Organization customer can only open a maximum of 1 saving account") {
		message = "Khách hàng tổ chức chỉ được mở 1 tài khoản tiết kiệm"
		details = "Ràng buộc nghiệp vụ: Khách hàng tổ chức không thể mở thêm tài khoản tiết kiệm"
	} else if strings.Contains(details, "Organization customer can only open a maximum of 1 loan account") {
		message = "Khách hàng tổ chức chỉ được mở 1 tài khoản vay"
		details = "Ràng buộc nghiệp vụ: Khách hàng tổ chức không thể mở thêm tài khoản vay"
	} else if strings.Contains(details, "foreign key constraint") {
		message = "Thông tin không hợp lệ"
		details = "Chi nhánh, khách hàng hoặc nhân viên được chọn không tồn tại trong hệ thống"
	} else if strings.Contains(details, "validation") {
		message = "Dữ liệu không hợp lệ"
		details = "Vui lòng kiểm tra lại thông tin đã nhập"
	}

	ShowErrorPage(w, r, title, message, details, http.StatusBadRequest)
}

// ShowValidationError hiển thị lỗi validation
func ShowValidationError(w http.ResponseWriter, r *http.Request, message string) {
	ShowErrorPage(w, r, "Lỗi dữ liệu", message, "Vui lòng kiểm tra lại thông tin đã nhập", http.StatusBadRequest)
}

// ShowNotFoundError hiển thị lỗi không tìm thấy
func ShowNotFoundError(w http.ResponseWriter, r *http.Request, resource string) {
	title := "Không tìm thấy"
	message := fmt.Sprintf("Không tìm thấy %s", resource)
	details := "Tài nguyên bạn đang tìm kiếm có thể đã bị xóa hoặc không tồn tại"

	ShowErrorPage(w, r, title, message, details, http.StatusNotFound)
}

// ShowInternalServerError hiển thị lỗi server
func ShowInternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	title := "Lỗi hệ thống"
	message := "Đã xảy ra lỗi trong quá trình xử lý"
	details := "Lỗi nội bộ hệ thống. Vui lòng thử lại sau"

	if err != nil {
		details = err.Error()
	}

	ShowErrorPage(w, r, title, message, details, http.StatusInternalServerError)
}
