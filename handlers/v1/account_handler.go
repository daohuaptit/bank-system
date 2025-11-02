package v1

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"bank-system/models"

	"github.com/gorilla/mux"
)

type AccountHandler struct {
	accountRepo models.AccountRepository
}

func NewAccountHandler(accountRepo models.AccountRepository) *AccountHandler {
	return &AccountHandler{
		accountRepo: accountRepo,
	}
}

// ListAccounts - Hiển thị danh sách tài khoản
func (h *AccountHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("search")
	accountType := r.URL.Query().Get("account_type")
	branchID := r.URL.Query().Get("branch_id")
	balanceRange := r.URL.Query().Get("balance_range")
	pageStr := r.URL.Query().Get("page")

	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	pageSize := 5

	var accounts []models.BankAccountWithDetails
	var totalResults int
	var err error

	if searchQuery != "" || accountType != "" || branchID != "" || balanceRange != "" {
		accounts, totalResults, err = h.accountRepo.SearchAccountsWithPagination(searchQuery, accountType, branchID, balanceRange, page, pageSize)
	} else {
		accounts, totalResults, err = h.accountRepo.GetAllWithPagination(page, pageSize)
	}

	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	// Calculate pagination
	totalPages := (totalResults + pageSize - 1) / pageSize
	startIdx := (page-1)*pageSize + 1
	endIdx := startIdx + len(accounts) - 1
	if endIdx > totalResults {
		endIdx = totalResults
	}

	// Generate page numbers for pagination
	var pageNumbers []int
	for i := 1; i <= totalPages; i++ {
		pageNumbers = append(pageNumbers, i)
	}

	data := map[string]interface{}{
		"Accounts":     accounts,
		"SearchQuery":  searchQuery,
		"AccountType":  accountType,
		"BranchID":     branchID,
		"BalanceRange": balanceRange,
		"CurrentPage":  page,
		"TotalPages":   totalPages,
		"TotalResults": totalResults,
		"StartIdx":     startIdx,
		"EndIdx":       endIdx,
		"PageNumbers":  pageNumbers,
		"Title":        "Danh sách Tài khoản Ngân hàng",
		"CurrentDate":  time.Now().Format("2/1/2006"),
	}

	// Template functions for pagination
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
	}

	tmpl, err := template.New("list.html").Funcs(funcMap).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/accounts/list.html",
	)
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		ShowInternalServerError(w, r, err)
		return
	}
}

// ShowCreateAccountForm - Hiển thị form tạo tài khoản
func (h *AccountHandler) ShowCreateAccountForm(w http.ResponseWriter, r *http.Request) {
	// Lấy danh sách branches, customers, employees để hiển thị trong dropdown
	branches, err := h.getBranches()
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	customers, err := h.getCustomers()
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	employees, err := h.getEmployees()
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	data := map[string]interface{}{
		"Title":       "Thêm Tài khoản mới",
		"CurrentDate": time.Now().Format("2/1/2006"),
		"Branches":    branches,
		"Customers":   customers,
		"Employees":   employees,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/accounts/create.html",
	)
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		ShowInternalServerError(w, r, err)
		return
	}
}

// CreateAccount - Tạo tài khoản mới
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ShowErrorPage(w, r, "Phương thức không được hỗ trợ", "Chỉ hỗ trợ phương thức POST", "Vui lòng sử dụng form để gửi dữ liệu", http.StatusMethodNotAllowed)
		return
	}

	// Parse form values
	accountType := r.FormValue("account_type")
	branchID := r.FormValue("branch_id")
	customerID := r.FormValue("customer_id")
	employeeID := r.FormValue("opening_employee_id")

	// Validate required fields
	if accountType == "" || branchID == "" || customerID == "" {
		ShowValidationError(w, r, "Thiếu thông tin bắt buộc: loại tài khoản, mã chi nhánh, mã khách hàng")
		return
	}

	// Validate account type
	validAccountTypes := map[string]bool{
		"debit": true, "saving": true, "credit": true, "loan": true,
	}
	if !validAccountTypes[accountType] {
		ShowValidationError(w, r, "Loại tài khoản không hợp lệ")
		return
	}

	// Validate foreign key references exist
	if err := h.validateForeignKeys(branchID, customerID, employeeID); err != nil {
		ShowValidationError(w, r, err.Error())
		return
	}

	// Auto-generate account ID
	accountID := fmt.Sprintf("%s-%s-%06d", branchID,
		map[string]string{
			"debit":  "DBT",
			"saving": "SAV",
			"credit": "CRD",
			"loan":   "LOA",
		}[accountType],
		time.Now().Unix()%1000000)

	// Parse balance
	balanceStr := r.FormValue("balance")
	balance, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		ShowValidationError(w, r, "Số dư không hợp lệ")
		return
	}

	// Parse credit limit
	creditLimitStr := r.FormValue("credit_limit")
	var creditLimit sql.NullFloat64
	if creditLimitStr != "" {
		creditLimitVal, err := strconv.ParseFloat(creditLimitStr, 64)
		if err != nil {
			ShowValidationError(w, r, "Hạn mức tín dụng không hợp lệ")
			return
		}
		creditLimit = sql.NullFloat64{Float64: creditLimitVal, Valid: true}
	}

	// Parse min balance
	minBalanceStr := r.FormValue("min_balance")
	var minBalance sql.NullFloat64
	if minBalanceStr != "" {
		minBalanceVal, err := strconv.ParseFloat(minBalanceStr, 64)
		if err != nil {
			ShowValidationError(w, r, "Số dư tối thiểu không hợp lệ")
			return
		}
		minBalance = sql.NullFloat64{Float64: minBalanceVal, Valid: true}
	}

	// Validate based on account type
	if accountType == "credit" || accountType == "loan" {
		if !creditLimit.Valid {
			ShowValidationError(w, r, "Hạn mức tín dụng là bắt buộc cho tài khoản tín dụng/vay")
			return
		}
	} else if accountType == "debit" || accountType == "saving" {
		if !minBalance.Valid {
			ShowValidationError(w, r, "Số dư tối thiểu là bắt buộc cho tài khoản gửi tiền/tiết kiệm")
			return
		}
	}

	openDateStr := r.FormValue("open_date")
	openDate, err := time.Parse("2006-01-02", openDateStr)
	if err != nil {
		openDate = time.Now()
	}

	// Create account
	account := &models.BankAccount{
		AccountID:       accountID,
		AccountTypeCode: accountType,
		Balance:         sql.NullFloat64{Float64: balance, Valid: true},
		CreditLimit:     creditLimit,
		MinBalance:      minBalance,
		CustomerID:      customerID,
		BranchID:        branchID,
		EmployeeID:      employeeID,
		OpenDate:        openDate,
	}

	if err := h.accountRepo.Create(account); err != nil {
		ShowAccountCreationError(w, r, err)
		return
	}

	// Redirect to accounts list
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

// ShowEditAccountForm - Hiển thị form sửa tài khoản
func (h *AccountHandler) ShowEditAccountForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	account, err := h.accountRepo.GetByID(accountID)
	if err != nil {
		ShowNotFoundError(w, r, "tài khoản")
		return
	}

	data := map[string]interface{}{
		"Title":       "Sửa thông tin Tài khoản",
		"Account":     account,
		"CurrentDate": time.Now().Format("2/1/2006"),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/accounts/edit.html",
	)
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		ShowInternalServerError(w, r, err)
		return
	}
}

// UpdateAccount - Cập nhật tài khoản
func (h *AccountHandler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ShowErrorPage(w, r, "Phương thức không được hỗ trợ", "Chỉ hỗ trợ phương thức POST", "Vui lòng sử dụng form để gửi dữ liệu", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	accountID := vars["id"]

	// Parse form values
	accountType := r.FormValue("account_type")
	balanceStr := r.FormValue("balance")
	balance, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		ShowValidationError(w, r, "Số dư không hợp lệ")
		return
	}

	// Parse credit limit
	creditLimitStr := r.FormValue("credit_limit")
	var creditLimit sql.NullFloat64
	if creditLimitStr != "" {
		creditLimitVal, err := strconv.ParseFloat(creditLimitStr, 64)
		if err != nil {
			ShowValidationError(w, r, "Hạn mức tín dụng không hợp lệ")
			return
		}
		creditLimit = sql.NullFloat64{Float64: creditLimitVal, Valid: true}
	}

	// Parse min balance
	minBalanceStr := r.FormValue("min_balance")
	var minBalance sql.NullFloat64
	if minBalanceStr != "" {
		minBalanceVal, err := strconv.ParseFloat(minBalanceStr, 64)
		if err != nil {
			ShowValidationError(w, r, "Số dư tối thiểu không hợp lệ")
			return
		}
		minBalance = sql.NullFloat64{Float64: minBalanceVal, Valid: true}
	}

	customerID := r.FormValue("customer_id")
	branchID := r.FormValue("branch_id")
	employeeID := r.FormValue("opening_employee_id")
	openDateStr := r.FormValue("open_date")
	openDate, err := time.Parse("2006-01-02", openDateStr)
	if err != nil {
		openDate = time.Now()
	}

	// Create account
	account := &models.BankAccount{
		AccountID:       accountID,
		AccountTypeCode: accountType,
		Balance:         sql.NullFloat64{Float64: balance, Valid: true},
		CreditLimit:     creditLimit,
		MinBalance:      minBalance,
		CustomerID:      customerID,
		BranchID:        branchID,
		EmployeeID:      employeeID,
		OpenDate:        openDate,
	}

	if err := h.accountRepo.Update(account); err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	// Redirect to accounts list
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

// DeleteAccount - Xóa tài khoản
func (h *AccountHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ShowErrorPage(w, r, "Phương thức không được hỗ trợ", "Chỉ hỗ trợ phương thức POST", "Vui lòng sử dụng form để gửi dữ liệu", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	accountID := vars["id"]

	if err := h.accountRepo.Delete(accountID); err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

// GetAccountDetails - Lấy thông tin chi tiết tài khoản (API)
func (h *AccountHandler) GetAccountDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	account, err := h.accountRepo.GetByID(accountID)
	if err != nil {
		ShowNotFoundError(w, r, "tài khoản")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Simple JSON response
	jsonResponse := fmt.Sprintf(`{
		"account_id": "%s",
		"account_type": "%s",
		"balance": %f,
		"customer_id": "%s",
		"branch_id": "%s"
	}`, account.AccountID, account.AccountTypeCode, account.Balance.Float64, account.CustomerID, account.BranchID)

	w.Write([]byte(jsonResponse))
}

// GetAllAccounts - API endpoint để lấy tất cả tài khoản (JSON)
func (h *AccountHandler) GetAllAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.accountRepo.GetAll()
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Convert to JSON response
	type AccountResponse struct {
		AccountID    string  `json:"AccountID"`
		CustomerName string  `json:"CustomerName"`
		Balance      float64 `json:"Balance"`
		AccountType  string  `json:"AccountType"`
		BranchName   string  `json:"BranchName"`
	}

	var response []AccountResponse
	for _, account := range accounts {
		response = append(response, AccountResponse{
			AccountID:    account.AccountID,
			CustomerName: account.CustomerName,
			Balance:      account.Balance.Float64,
			AccountType:  account.AccountTypeCode,
			BranchName:   account.BranchName,
		})
	}

	json.NewEncoder(w).Encode(response)
}

// validateForeignKeys - Kiểm tra các foreign key có tồn tại trong database
func (h *AccountHandler) validateForeignKeys(branchID, customerID, employeeID string) error {
	// Kiểm tra branch_id
	var branchExists bool
	err := h.accountRepo.CheckBranchExists(branchID)
	if err != nil {
		return fmt.Errorf("chi nhánh '%s' không tồn tại", branchID)
	}

	// Kiểm tra customer_id
	err = h.accountRepo.CheckCustomerExists(customerID)
	if err != nil {
		return fmt.Errorf("khách hàng '%s' không tồn tại", customerID)
	}

	// Kiểm tra employee_id (nếu có)
	if employeeID != "" {
		err = h.accountRepo.CheckEmployeeExists(employeeID)
		if err != nil {
			return fmt.Errorf("nhân viên '%s' không tồn tại", employeeID)
		}
	}

	_ = branchExists // Tránh warning unused variable
	return nil
}

// getBranches - Lấy danh sách chi nhánh
func (h *AccountHandler) getBranches() ([]map[string]string, error) {
	// Sử dụng accountRepo để truy cập database
	rows, err := h.accountRepo.GetDB().Query("SELECT branchid, branch_name FROM branch ORDER BY branchid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var branches []map[string]string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		branches = append(branches, map[string]string{
			"id":   id,
			"name": name,
		})
	}
	return branches, nil
}

// getCustomers - Lấy danh sách khách hàng
func (h *AccountHandler) getCustomers() ([]map[string]string, error) {
	rows, err := h.accountRepo.GetDB().Query("SELECT customerid, name FROM customer ORDER BY customerid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []map[string]string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		customers = append(customers, map[string]string{
			"id":   id,
			"name": name,
		})
	}
	return customers, nil
}

// getEmployees - Lấy danh sách nhân viên
func (h *AccountHandler) getEmployees() ([]map[string]string, error) {
	rows, err := h.accountRepo.GetDB().Query("SELECT employeeid, name FROM employee ORDER BY employeeid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []map[string]string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		employees = append(employees, map[string]string{
			"id":   id,
			"name": name,
		})
	}
	return employees, nil
}
