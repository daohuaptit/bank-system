// handlers/v1/dashboard_handler.go
package v1

import (
	"encoding/json"
	"html/template"
	"net/http"
	"time"

	"bank-system/models"
)

type DashboardHandler struct {
	accountRepo     models.AccountRepository
	transactionRepo models.TransactionRepository
	customerRepo    models.CustomerRepository
	employeeRepo    models.EmployeeRepository
}

func NewDashboardHandler(accountRepo models.AccountRepository, transactionRepo models.TransactionRepository, customerRepo models.CustomerRepository, employeeRepo models.EmployeeRepository) *DashboardHandler {
	return &DashboardHandler{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		customerRepo:    customerRepo,
		employeeRepo:    employeeRepo,
	}
}

// ShowDashboard - Hiển thị trang dashboard
func (h *DashboardHandler) ShowDashboard(w http.ResponseWriter, r *http.Request) {
	// Lấy dữ liệu thống kê từ database
	stats, err := h.getDashboardStats()
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy dữ liệu biểu đồ
	chartData, err := h.getChartData()
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu biểu đồ: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":       "Trang chủ",
		"CurrentDate": time.Now().Format("2/1/2006"),
		"Stats":       stats,
		"ChartData":   chartData,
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
	}).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/dashboard.html",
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

// DashboardStats chứa các thống kê chính của dashboard
type DashboardStats struct {
	TotalAccounts   int     `json:"total_accounts"`
	TotalCreditDebt float64 `json:"total_credit_debt"`
	TotalDeposits   float64 `json:"total_deposits"`
	InterestProfit  float64 `json:"interest_profit"`
}

// ChartData chứa dữ liệu cho biểu đồ
type ChartData struct {
	TransactionData []models.TransactionMonthData `json:"transaction_data"`
	CustomerData    []models.CustomerTypeData     `json:"customer_data"`
}

// getDashboardStats lấy các thống kê chính từ database
func (h *DashboardHandler) getDashboardStats() (*DashboardStats, error) {
	// Lấy tổng số tài khoản
	totalAccounts, err := h.accountRepo.GetTotalAccounts()
	if err != nil {
		return nil, err
	}

	// Lấy tổng nợ tín dụng
	totalCreditDebt, err := h.accountRepo.GetTotalCreditDebt()
	if err != nil {
		return nil, err
	}

	// Lấy tổng tiền gửi
	totalDeposits, err := h.accountRepo.GetTotalDeposits()
	if err != nil {
		return nil, err
	}

	// Tính lợi nhuận lãi suất (giả định 6.5% lãi suất trung bình)
	interestProfit := totalDeposits * 0.065

	return &DashboardStats{
		TotalAccounts:   totalAccounts,
		TotalCreditDebt: totalCreditDebt,
		TotalDeposits:   totalDeposits,
		InterestProfit:  interestProfit,
	}, nil
}

// getChartData lấy dữ liệu cho biểu đồ
func (h *DashboardHandler) getChartData() (*ChartData, error) {
	// Lấy dữ liệu giao dịch theo tháng (3 tháng gần nhất)
	transactionData, err := h.transactionRepo.GetTransactionCountByMonth(3)
	if err != nil {
		return nil, err
	}

	// Lấy dữ liệu phân bố khách hàng
	customerData, err := h.customerRepo.GetCustomerTypeDistribution()
	if err != nil {
		return nil, err
	}

	return &ChartData{
		TransactionData: transactionData,
		CustomerData:    customerData,
	}, nil
}
