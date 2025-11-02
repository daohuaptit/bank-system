package v1

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"bank-system/models"
)

type ReportHandler struct {
	accountRepo     models.AccountRepository
	transactionRepo models.TransactionRepository
	customerRepo    models.CustomerRepository
}

func NewReportHandler(accountRepo models.AccountRepository, transactionRepo models.TransactionRepository, customerRepo models.CustomerRepository) *ReportHandler {
	return &ReportHandler{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		customerRepo:    customerRepo,
	}
}

// ShowReports - Hiển thị trang báo cáo
func (h *ReportHandler) ShowReports(w http.ResponseWriter, r *http.Request) {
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

	// Lấy dữ liệu báo cáo
	reportData, err := h.getReportData(currentMonth, currentYear)
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu báo cáo: "+err.Error(), http.StatusInternalServerError)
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
		"Title":        "Báo cáo Tài chính",
		"CurrentDate":  time.Now().Format("2/1/2006"),
		"CurrentMonth": currentMonth,
		"CurrentYear":  currentYear,
		"Months":       months,
		"Years":        years,
		"ReportData":   reportData,
	}

	tmpl, err := template.New("layout").Funcs(template.FuncMap{
		"toJSON": func(v interface{}) string {
			bytes, _ := json.Marshal(v)
			return string(bytes)
		},
		"div": func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		},
		"add": func(a, b int) int {
			return a + b
		},
	}).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/reports/reports.html",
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

// ReportData chứa tất cả dữ liệu báo cáo
type ReportData struct {
	CreditAccounts  []models.CreditAccountReport `json:"credit_accounts"`
	TopCustomers    []models.TopCustomerReport   `json:"top_customers"`
	InterestSummary models.InterestSummary       `json:"interest_summary"`
}

// getReportData lấy tất cả dữ liệu báo cáo
func (h *ReportHandler) getReportData(month, year int) (*ReportData, error) {
	// Lấy danh sách tài khoản tín dụng
	creditAccounts, err := h.accountRepo.GetCreditAccountsReport()
	if err != nil {
		return nil, err
	}

	// Lấy top 10 khách hàng có tiền gửi nhiều nhất
	topCustomers, err := h.customerRepo.GetTopCustomersByDeposits(10)
	if err != nil {
		return nil, err
	}

	// Lấy tổng kết lãi suất
	interestSummary, err := h.accountRepo.GetInterestSummary(month, year)
	if err != nil {
		return nil, err
	}

	return &ReportData{
		CreditAccounts:  creditAccounts,
		TopCustomers:    topCustomers,
		InterestSummary: interestSummary,
	}, nil
}

// ShowTopCustomers - Hiển thị top 10 khách hàng có tiền gửi nhiều nhất
func (h *ReportHandler) ShowTopCustomers(w http.ResponseWriter, r *http.Request) {
	// Lấy top 10 khách hàng có tiền gửi nhiều nhất
	topCustomers, err := h.customerRepo.GetTopCustomersByDeposits(10)
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu khách hàng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":        "Top 10 Khách hàng",
		"CurrentDate":  time.Now().Format("2/1/2006"),
		"TopCustomers": topCustomers,
	}

	tmpl, err := template.New("layout").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/reports/top_customers.html",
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

// ShowCreditAccounts - Hiển thị tài khoản tín dụng có nợ tồn đọng
func (h *ReportHandler) ShowCreditAccounts(w http.ResponseWriter, r *http.Request) {
	// Lấy danh sách tài khoản tín dụng có nợ
	creditAccounts, err := h.accountRepo.GetCreditAccountsReport()
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu tài khoản tín dụng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":          "Tài khoản Tín dụng",
		"CurrentDate":    time.Now().Format("2/1/2006"),
		"CreditAccounts": creditAccounts,
	}

	tmpl, err := template.New("layout").ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/reports/credit_accounts.html",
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

// ShowInterestPayments - Hiển thị lãi suất phải trả cho khách hàng
func (h *ReportHandler) ShowInterestPayments(w http.ResponseWriter, r *http.Request) {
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

	// Lấy tổng kết lãi suất
	interestSummary, err := h.accountRepo.GetInterestSummary(currentMonth, currentYear)
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu lãi suất: "+err.Error(), http.StatusInternalServerError)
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
		"Title":           "Lãi suất Khách hàng",
		"CurrentDate":     time.Now().Format("2/1/2006"),
		"CurrentMonth":    currentMonth,
		"CurrentYear":     currentYear,
		"Months":          months,
		"Years":           years,
		"InterestSummary": interestSummary,
	}

	tmpl, err := template.New("layout").Funcs(template.FuncMap{
		"div": func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		},
	}).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/reports/interest_payments.html",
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
