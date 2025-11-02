package v1

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"bank-system/models"

	"github.com/gorilla/mux"
)

type SalaryHandler struct {
	commissionRepo models.CommissionRepository
	employeeRepo   models.EmployeeRepository
}

func NewSalaryHandler(commissionRepo models.CommissionRepository, employeeRepo models.EmployeeRepository) *SalaryHandler {
	return &SalaryHandler{
		commissionRepo: commissionRepo,
		employeeRepo:   employeeRepo,
	}
}

// ShowSalaryPage - Hiển thị trang tính lương
func (h *SalaryHandler) ShowSalaryPage(w http.ResponseWriter, r *http.Request) {
	// Lấy tháng và năm hiện tại
	now := time.Now()
	currentMonth := int(now.Month())
	currentYear := now.Year()

	// Parse tháng và năm từ query params nếu có
	monthStr := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	if monthStr != "" {
		if month, err := strconv.Atoi(monthStr); err == nil && month >= 1 && month <= 12 {
			currentMonth = month
		}
	}

	if yearStr != "" {
		if year, err := strconv.Atoi(yearStr); err == nil && year >= 2020 && year <= 2030 {
			currentYear = year
		}
	}

	// Lấy danh sách commission theo tháng
	commissions, err := h.commissionRepo.GetAllByMonth(currentMonth, currentYear)
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy tổng lương của tất cả nhân viên trong tháng
	totalSalary, err := h.commissionRepo.GetTotalSalaryByMonth(currentMonth, currentYear)
	if err != nil {
		http.Error(w, "Lỗi truy vấn tổng lương: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Tạo danh sách tháng để dropdown
	months := []struct {
		Value int
		Name  string
	}{
		{1, "Tháng 1"}, {2, "Tháng 2"}, {3, "Tháng 3"}, {4, "Tháng 4"},
		{5, "Tháng 5"}, {6, "Tháng 6"}, {7, "Tháng 7"}, {8, "Tháng 8"},
		{9, "Tháng 9"}, {10, "Tháng 10"}, {11, "Tháng 11"}, {12, "Tháng 12"},
	}

	// Tạo danh sách năm để dropdown
	var years []int
	for year := 2020; year <= 2030; year++ {
		years = append(years, year)
	}

	data := map[string]interface{}{
		"Title":          "Tính lương Nhân viên",
		"CurrentDate":    time.Now().Format("2/1/2006"),
		"CurrentMonth":   currentMonth,
		"CurrentYear":    currentYear,
		"Commissions":    commissions,
		"Months":         months,
		"Years":          years,
		"TotalEmployees": len(commissions),
		"TotalSalary":    totalSalary,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/employees/salary.html",
	)
	if err != nil {
		http.Error(w, "Lỗi template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ShowEmployeeSalary - Hiển thị lương của một nhân viên cụ thể
// Hiển thị toàn bộ tất cả giao dịch tạo các tài khoản theo tháng của nhân viên đó cùng số hoa hồng nhận đươc
// theo từng giao dịch
func (h *SalaryHandler) ShowEmployeeSalary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["id"]

	// Lấy tháng và năm từ query params
	monthStr := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	now := time.Now()
	currentMonth := int(now.Month())
	currentYear := now.Year()

	if monthStr != "" {
		if month, err := strconv.Atoi(monthStr); err == nil && month >= 1 && month <= 12 {
			currentMonth = month
		}
	}

	if yearStr != "" {
		if year, err := strconv.Atoi(yearStr); err == nil && year >= 2020 && year <= 2030 {
			currentYear = year
		}
	}

	// Lấy thông tin nhân viên
	employee, err := h.employeeRepo.GetByIDForSalary(employeeID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
		return
	}

	// Lấy hoa hồng của nhân viên trong tháng
	commission, err := h.commissionRepo.GetByEmployeeAndMonth(employeeID, currentMonth, currentYear)
	if err != nil && err.Error() != "sql: no rows in result set" {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy chi tiết giao dịch tạo tài khoản của nhân viên trong tháng
	transactionDetails, err := h.commissionRepo.GetEmployeeTransactionDetails(employeeID, currentMonth, currentYear)
	if err != nil {
		http.Error(w, "Lỗi truy vấn chi tiết giao dịch: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Tính tổng lương
	var totalSalary float64
	if commission != nil {
		totalSalary = employee.Salary + commission.CommissionAmount
	} else {
		totalSalary = employee.Salary
	}

	data := map[string]interface{}{
		"Title":              "Chi tiết lương nhân viên " + employee.Name,
		"CurrentDate":        time.Now().Format("2/1/2006"),
		"CurrentMonth":       currentMonth,
		"CurrentYear":        currentYear,
		"Employee":           employee,
		"Commission":         commission,
		"TransactionDetails": transactionDetails,
		"TotalSalary":        totalSalary,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/employees/employee_salary.html",
	)
	if err != nil {
		http.Error(w, "Lỗi template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
