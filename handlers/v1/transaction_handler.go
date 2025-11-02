// handlers/v1/transaction_handler.go
package v1

import (
	"bank-system/models"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type TransactionHandler struct {
	transactionRepo      models.TransactionRepository
	accountRepo          models.AccountRepository
	transactionProcessor *TransactionProcessor
}

func NewTransactionHandler(transactionRepo models.TransactionRepository, accountRepo models.AccountRepository) *TransactionHandler {
	processor := NewTransactionProcessor(accountRepo, transactionRepo)
	return &TransactionHandler{
		transactionRepo:      transactionRepo,
		accountRepo:          accountRepo,
		transactionProcessor: processor,
	}
}

// ListTransactions - Hiển thị danh sách giao dịch với pagination
func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	// Get search parameters
	searchQuery := strings.TrimSpace(r.URL.Query().Get("search"))
	accountID := r.URL.Query().Get("account")
	customerID := r.URL.Query().Get("customer")
	employeeID := r.URL.Query().Get("employee")
	transactionType := r.URL.Query().Get("transaction_type")
	state := r.URL.Query().Get("state")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	// Get pagination parameters
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	pageSize := 10 // Hiển thị 10 giao dịch/trang

	var transactions []models.TransactionWithDetails
	var totalResults int
	var err error

	// Determine which method to use based on search criteria
	if searchQuery != "" || transactionType != "" || state != "" || (startDate != "" && endDate != "") {
		// Use search method with pagination
		transactions, totalResults, err = h.transactionRepo.SearchTransactionsWithPagination(searchQuery, transactionType, state, startDate, endDate, page, pageSize)
	} else if accountID != "" {
		transactions, err = h.transactionRepo.GetByAccount(accountID)
		totalResults = len(transactions)
	} else if customerID != "" {
		transactions, err = h.transactionRepo.GetByCustomer(customerID)
		totalResults = len(transactions)
	} else if employeeID != "" {
		transactions, err = h.transactionRepo.GetByEmployee(employeeID)
		totalResults = len(transactions)
	} else {
		// Get all transactions with pagination
		transactions, totalResults, err = h.transactionRepo.GetAllWithPagination(page, pageSize)
	}

	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	// Calculate pagination info
	totalPages := (totalResults + pageSize - 1) / pageSize
	startIndex := (page-1)*pageSize + 1
	endIndex := startIndex + len(transactions) - 1
	if endIndex > totalResults {
		endIndex = totalResults
	}

	// Generate page numbers for pagination
	var pageNumbers []int
	maxVisiblePages := 5
	startPage := page - maxVisiblePages/2
	if startPage < 1 {
		startPage = 1
	}
	endPage := startPage + maxVisiblePages - 1
	if endPage > totalPages {
		endPage = totalPages
		startPage = endPage - maxVisiblePages + 1
		if startPage < 1 {
			startPage = 1
		}
	}
	for i := startPage; i <= endPage; i++ {
		pageNumbers = append(pageNumbers, i)
	}

	data := map[string]interface{}{
		"Error": func() string {
			if error := r.URL.Query().Get("error"); error != "" {
				return getErrorMessage(error)
			}
			return ""
		}(),
		"SuccessMessage":  getSuccessMessage(r.URL.Query().Get("success"), r.URL.Query().Get("id")),
		"Transactions":    transactions,
		"SearchQuery":     searchQuery,
		"AccountID":       accountID,
		"CustomerID":      customerID,
		"EmployeeID":      employeeID,
		"TransactionType": transactionType,
		"State":           state,
		"StartDate":       startDate,
		"EndDate":         endDate,
		"TotalResults":    totalResults,
		"CurrentPage":     page,
		"TotalPages":      totalPages,
		"PageNumbers":     pageNumbers,
		"StartIndex":      startIndex,
		"EndIndex":        endIndex,
		"Title":           "Danh sách Giao dịch",
		"CurrentDate":     time.Now().Format("2/1/2006"),
	}

	// Add template functions for pagination
	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	}

	tmpl, err := template.New("layout").Funcs(funcMap).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/transactions/list.html",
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

// CreateTransaction - Tạo giao dịch mới
// ShowCreateTransactionForm - Hiển thị form tạo giao dịch
func (h *TransactionHandler) ShowCreateTransactionForm(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Error": func() string {
			if error := r.URL.Query().Get("error"); error != "" {
				return getErrorMessage(error)
			}
			return ""
		}(),
		"SuccessMessage": getSuccessMessage(r.URL.Query().Get("success"), r.URL.Query().Get("id")),
		"Title":          "Tạo Giao dịch mới",
		"CurrentDate":    time.Now().Format("2/1/2006"),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/transactions/create.html",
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

// CreateTransaction - Xử lý tạo giao dịch mới
func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ShowErrorPage(w, r, "Phương thức không được hỗ trợ", "Chỉ hỗ trợ phương thức POST", "Vui lòng sử dụng form để gửi dữ liệu", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		ShowValidationError(w, r, "Lỗi xử lý dữ liệu form: "+err.Error())
		return
	}

	// Validate required fields
	transactionType := strings.TrimSpace(r.FormValue("transaction_type"))
	amountStr := strings.TrimSpace(r.FormValue("amount"))
	accountID := strings.TrimSpace(r.FormValue("account_id"))
	employeeID := strings.TrimSpace(r.FormValue("employee_id"))
	description := strings.TrimSpace(r.FormValue("description"))
	toAccountID := strings.TrimSpace(r.FormValue("to_account_id"))

	if transactionType == "" || amountStr == "" || accountID == "" || employeeID == "" {
		ShowValidationError(w, r, "Vui lòng điền đầy đủ thông tin bắt buộc!")
		return
	}

	// Parse amount
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		ShowValidationError(w, r, "Số tiền không hợp lệ!")
		return
	}

	// Validate transaction type
	validTypes := []string{"deposit", "withdraw", "transfer", "fee-charge", "payment", "loan", "repayment"}
	isValidType := false
	for _, validType := range validTypes {
		if transactionType == validType {
			isValidType = true
			break
		}
	}
	if !isValidType {
		ShowValidationError(w, r, "Loại giao dịch không hợp lệ!")
		return
	}

	// For transfer, validate to_account_id
	if transactionType == "transfer" && toAccountID == "" {
		ShowValidationError(w, r, "Vui lòng chọn tài khoản đích cho giao dịch chuyển khoản!")
		return
	}

	// For transfer, ensure from and to accounts are different
	if transactionType == "transfer" && accountID == toAccountID {
		ShowValidationError(w, r, "Tài khoản nguồn và tài khoản đích không được giống nhau!")
		return
	}

	// Validate field lengths to prevent "value too long" errors
	if len(accountID) > 20 {
		ShowValidationError(w, r, "Mã tài khoản quá dài (tối đa 20 ký tự)")
		return
	}
	if len(employeeID) > 10 {
		ShowValidationError(w, r, "Mã nhân viên quá dài (tối đa 10 ký tự)")
		return
	}
	if transactionType == "transfer" && len(toAccountID) > 20 {
		ShowValidationError(w, r, "Mã tài khoản đích quá dài (tối đa 20 ký tự)")
		return
	}
	if len(description) > 1000 { // Reasonable limit for description
		ShowValidationError(w, r, "Mô tả quá dài (tối đa 1000 ký tự)")
		return
	}

	// Generate transaction ID (đảm bảo không vượt quá 20 ký tự)
	// Format: TXN + YYMMDD + HHMMSS (TXN + 12 ký tự = 15 ký tự total)
	now := time.Now()
	transactionID := fmt.Sprintf("TXN%02d%02d%02d%02d%02d%02d",
		now.Year()%100, now.Month(), now.Day(),
		now.Hour(), now.Minute(), now.Second())

	// Debug: Log field lengths
	fmt.Printf("DEBUG - Field lengths:\n")
	fmt.Printf("- TransactionID: %s (%d chars)\n", transactionID, len(transactionID))
	fmt.Printf("- AccountID: %s (%d chars)\n", accountID, len(accountID))
	fmt.Printf("- EmployeeID: %s (%d chars)\n", employeeID, len(employeeID))
	fmt.Printf("- ToAccountID: %s (%d chars)\n", toAccountID, len(toAccountID))
	fmt.Printf("- Description: %s (%d chars)\n", description, len(description))

	// Create transaction object
	transaction := &models.Transaction{
		TransactionID:   transactionID,
		TransactionType: transactionType,
		Amount:          amount,
		Date:            time.Now(),
		State:           "success",
		Description:     description,
		AccountID:       accountID,
		EmployeeID:      employeeID,
	}

	// For transfer, set FromAccountID
	if transactionType == "transfer" {
		transaction.FromAccountID = &accountID
		transaction.AccountID = toAccountID // For transfer, AccountID is the destination
	}

	// Xử lý giao dịch với business logic đầy đủ
	if err := h.transactionProcessor.ProcessTransaction(transaction); err != nil {
		// Phân tích lỗi để đưa ra thông báo phù hợp
		errorMsg := "Không thể thực hiện giao dịch"
		details := err.Error()

		if strings.Contains(details, "value too long for type character varying") {
			errorMsg = "Lỗi định dạng dữ liệu"
			details = fmt.Sprintf("Một trong các trường dữ liệu vượt quá độ dài cho phép.\nChi tiết: %s\n\nDữ liệu gửi:\n- TransactionID: %s (%d ký tự)\n- AccountID: %s (%d ký tự)\n- EmployeeID: %s (%d ký tự)\n- ToAccountID: %s (%d ký tự)",
				err.Error(), transactionID, len(transactionID), accountID, len(accountID), employeeID, len(employeeID), toAccountID, len(toAccountID))
		} else if strings.Contains(details, "Exceeds credit limit") {
			errorMsg = "Thanh toán vượt hạn mức tín dụng"
			details = fmt.Sprintf("Thanh toán vượt hạn mức tín dụng.\nChi tiết: %s\n\nDữ liệu gửi:\n- TransactionID: %s (%d ký tự)\n- AccountID: %s (%d ký tự)\n- EmployeeID: %s (%d ký tự)\n- ToAccountID: %s (%d ký tự)",
				err.Error(), transactionID, len(transactionID), accountID, len(accountID), employeeID, len(employeeID), toAccountID, len(toAccountID))
		} else if strings.Contains(details, "foreign key constraint") {
			errorMsg = "Thông tin không hợp lệ"
			details = "Tài khoản hoặc nhân viên được chọn không tồn tại trong hệ thống"
		} else if strings.Contains(details, "violates check constraint") {
			errorMsg = "Dữ liệu không hợp lệ"
			details = "Dữ liệu nhập vào không đúng quy tắc nghiệp vụ"
		} else if strings.Contains(details, "không hỗ trợ giao dịch") {
			errorMsg = "Loại giao dịch không được hỗ trợ"
			details = err.Error()
		} else if strings.Contains(details, "Số dư không đủ") {
			errorMsg = "Số dư không đủ"
			details = err.Error()
		} else if strings.Contains(details, "vượt hạn mức") {
			errorMsg = "Vượt hạn mức tín dụng"
			details = err.Error()
		}

		ShowErrorPage(w, r, "Lỗi thực hiện giao dịch", errorMsg, details, http.StatusBadRequest)
		return
	}

	// Redirect to transactions list with success message
	http.Redirect(w, r, "/transactions?success=transaction_created&id="+transactionID, http.StatusSeeOther)
}

// GetTransactionDetails - API endpoint để lấy chi tiết giao dịch (JSON)
func (h *TransactionHandler) GetTransactionDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	transactionID := vars["id"]

	transaction, err := h.transactionRepo.GetByID(transactionID)
	if err != nil {
		ShowInternalServerError(w, r, err)
		return
	}

	if transaction == nil {
		ShowNotFoundError(w, r, "giao dịch")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(transaction)
}

// getErrorMessage - Convert error code to Vietnamese message
func getErrorMessage(errorCode string) string {
	switch errorCode {
	case "missing_required_fields":
		return "Vui lòng điền đầy đủ thông tin bắt buộc!"
	case "invalid_amount":
		return "Số tiền không hợp lệ!"
	case "invalid_transaction_type":
		return "Loại giao dịch không hợp lệ!"
	case "missing_to_account":
		return "Vui lòng chọn tài khoản đích cho giao dịch chuyển khoản!"
	case "same_account_transfer":
		return "Tài khoản nguồn và tài khoản đích không được giống nhau!"
	case "create_failed":
		return "Không thể tạo giao dịch. Vui lòng thử lại!"
	default:
		return "Có lỗi xảy ra. Vui lòng thử lại!"
	}
}

// getSuccessMessage - Convert success code to Vietnamese message
func getSuccessMessage(successCode, id string) string {
	switch successCode {
	case "transaction_created":
		return fmt.Sprintf("Giao dịch %s đã được tạo thành công!", id)
	default:
		return ""
	}
}
