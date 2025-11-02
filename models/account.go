// models/account.go
package models

import (
	"database/sql"
	"fmt"
	"time"
)

type AccountType struct {
	AccountTypeCode     string  `json:"account_type_code" db:"accounttypecode"`
	AccountTypeName     string  `json:"account_type_name" db:"accounttypename"`
	Description         string  `json:"description" db:"description"`
	DefaultInterestRate float64 `json:"default_interest_rate" db:"defaultinterestrate"`
	MinBalance          float64 `json:"min_balance" db:"minbalance"`
}

type BankAccount struct {
	AccountID       string          `json:"account_id" db:"accountid"`
	AccountTypeCode string          `json:"account_type_code" db:"accounttypecode"`
	Balance         sql.NullFloat64 `json:"balance" db:"balance"`
	CurrentDebt     sql.NullFloat64 `json:"current_debt" db:"currentdebt"`
	CreditLimit     sql.NullFloat64 `json:"credit_limit" db:"creditlimit"`
	MinBalance      sql.NullFloat64 `json:"min_balance" db:"minbalance"`
	CustomerID      string          `json:"customer_id" db:"customerid"`
	BranchID        string          `json:"branch_id" db:"branchid"`
	EmployeeID      string          `json:"employee_id" db:"openingemployeeid"`
	OpenDate        time.Time       `json:"open_date" db:"opendate"`
}

type BankAccountWithDetails struct {
	BankAccount
	CustomerName string `json:"customer_name"`
	BranchName   string `json:"branch_name"`
	EmployeeName string `json:"employee_name"`
}

type AccountRepository interface {
	GetAll() ([]BankAccountWithDetails, error)
	GetByID(id string) (*BankAccountWithDetails, error)
	GetByCustomer(customerID string) ([]BankAccountWithDetails, error)
	GetByBranch(branchID string) ([]BankAccountWithDetails, error)
	SearchAccounts(searchQuery, accountType, branchID, balanceRange string) ([]BankAccountWithDetails, error)
	GetAllWithPagination(page, pageSize int) ([]BankAccountWithDetails, int, error)
	SearchAccountsWithPagination(searchQuery, accountType, branchID, balanceRange string, page, pageSize int) ([]BankAccountWithDetails, int, error)
	Create(account *BankAccount) error
	Update(account *BankAccount) error
	Delete(id string) error
	CheckBranchExists(branchID string) error
	CheckCustomerExists(customerID string) error
	CheckEmployeeExists(employeeID string) error
	GetDB() *sql.DB
	UpdateBalance(accountID string, newBalance float64) error
	GetTotalAccounts() (int, error)
	GetTotalCreditDebt() (float64, error)
	GetTotalDeposits() (float64, error)
	GetCreditAccountsReport() ([]CreditAccountReport, error)
	GetInterestSummary(month, year int) (InterestSummary, error)
}

type accountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) GetAll() ([]BankAccountWithDetails, error) {
	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		ORDER BY ba.opendate DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, nil
}

func (r *accountRepository) GetAllWithPagination(page, pageSize int) ([]BankAccountWithDetails, int, error) {
	// Get total count
	var totalCount int
	err := r.db.QueryRow("SELECT COUNT(*) FROM bankaccount").Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		ORDER BY ba.opendate DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, a)
	}

	return accounts, totalCount, nil
}

func (r *accountRepository) GetByID(id string) (*BankAccountWithDetails, error) {
	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE ba.accountid = $1
	`

	var a BankAccountWithDetails
	err := r.db.QueryRow(query, id).Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
		&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
		&a.CustomerName, &a.BranchName, &a.EmployeeName)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *accountRepository) GetByCustomer(customerID string) ([]BankAccountWithDetails, error) {
	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE ba.customerid = $1
		ORDER BY ba.opendate DESC
	`

	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, nil
}

func (r *accountRepository) GetByBranch(branchID string) ([]BankAccountWithDetails, error) {
	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE ba.branchid = $1
		ORDER BY ba.opendate DESC
	`

	rows, err := r.db.Query(query, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, nil
}

func (r *accountRepository) SearchAccounts(searchQuery, accountType, branchID, balanceRange string) ([]BankAccountWithDetails, error) {
	// Build dynamic query
	query := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	// Add search conditions
	if searchQuery != "" {
		query += fmt.Sprintf(" AND (ba.accountid ILIKE $%d OR c.name ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+searchQuery+"%")
		argIndex++
	}

	if accountType != "" {
		query += fmt.Sprintf(" AND ba.accounttypecode = $%d", argIndex)
		args = append(args, accountType)
		argIndex++
	}

	if branchID != "" {
		query += fmt.Sprintf(" AND ba.branchid = $%d", argIndex)
		args = append(args, branchID)
		argIndex++
	}

	// Add balance range conditions
	if balanceRange != "" {
		switch balanceRange {
		case "positive":
			query += fmt.Sprintf(" AND ba.balance > 0")
		case "zero":
			query += fmt.Sprintf(" AND ba.balance = 0")
		case "negative":
			query += fmt.Sprintf(" AND ba.currentdebt > 0")
		case "high":
			query += fmt.Sprintf(" AND ba.balance > 1000000")
		}
	}

	query += " ORDER BY ba.opendate DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, nil
}

func (r *accountRepository) SearchAccountsWithPagination(searchQuery, accountType, branchID, balanceRange string, page, pageSize int) ([]BankAccountWithDetails, int, error) {
	// Build count query
	countQuery := `
		SELECT COUNT(*)
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE 1=1
	`

	// Build search query
	searchQuerySQL := `
		SELECT ba.accountid, ba.accounttypecode, ba.balance, ba.creditlimit, ba.minbalance,
		       ba.customerid, ba.branchid, ba.openingemployeeid, ba.opendate,
		       c.name as customer_name, b.Branch_name as branch_name, e.name as employee_name
		FROM bankaccount ba
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		LEFT JOIN employee e ON ba.openingemployeeid = e.employeeid
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	// Add search conditions
	if searchQuery != "" {
		condition := fmt.Sprintf(" AND (ba.accountid ILIKE $%d OR c.name ILIKE $%d)", argIndex, argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, "%"+searchQuery+"%")
		argIndex++
	}

	if accountType != "" {
		condition := fmt.Sprintf(" AND ba.accounttypecode = $%d", argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, accountType)
		argIndex++
	}

	if branchID != "" {
		condition := fmt.Sprintf(" AND ba.branchid = $%d", argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, branchID)
		argIndex++
	}

	// Add balance range conditions
	if balanceRange != "" {
		var condition string
		switch balanceRange {
		case "positive":
			condition = " AND ba.balance > 0"
		case "zero":
			condition = " AND ba.balance = 0"
		case "negative":
			condition = " AND ba.currentdebt > 0"
		case "high":
			condition = " AND ba.balance > 1000000"
		}
		countQuery += condition
		searchQuerySQL += condition
	}

	// Get total count
	var totalCount int
	err := r.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Calculate offset and add pagination
	offset := (page - 1) * pageSize
	searchQuerySQL += " ORDER BY ba.opendate DESC LIMIT $" + fmt.Sprintf("%d", argIndex) + " OFFSET $" + fmt.Sprintf("%d", argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(searchQuerySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var accounts []BankAccountWithDetails
	for rows.Next() {
		var a BankAccountWithDetails
		err := rows.Scan(&a.AccountID, &a.AccountTypeCode, &a.Balance, &a.CreditLimit, &a.MinBalance,
			&a.CustomerID, &a.BranchID, &a.EmployeeID, &a.OpenDate,
			&a.CustomerName, &a.BranchName, &a.EmployeeName)
		if err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, a)
	}

	return accounts, totalCount, nil
}

func (r *accountRepository) Create(account *BankAccount) error {
	_, err := r.db.Exec(`
		INSERT INTO bankaccount (accountid, accounttypecode, balance, creditlimit, minbalance, customerid, branchid, openingemployeeid, opendate)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, account.AccountID, account.AccountTypeCode, account.Balance, account.CreditLimit, account.MinBalance,
		account.CustomerID, account.BranchID, account.EmployeeID, account.OpenDate)
	return err
}

func (r *accountRepository) Update(account *BankAccount) error {
	_, err := r.db.Exec(`
		UPDATE bankaccount 
		SET accounttypecode = $2, balance = $3, creditlimit = $4, minbalance = $5, customerid = $6, 
		    branchid = $7, openingemployeeid = $8, opendate = $9
		WHERE accountid = $1
	`, account.AccountID, account.AccountTypeCode, account.Balance, account.CreditLimit, account.MinBalance,
		account.CustomerID, account.BranchID, account.EmployeeID, account.OpenDate)
	return err
}

func (r *accountRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM bankaccount WHERE accountid = $1", id)
	return err
}

func (r *accountRepository) CheckBranchExists(branchID string) error {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM branch WHERE branchid = $1", branchID).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("branch not found")
	}
	return nil
}

func (r *accountRepository) CheckCustomerExists(customerID string) error {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM customer WHERE customerid = $1", customerID).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("customer not found")
	}
	return nil
}

func (r *accountRepository) CheckEmployeeExists(employeeID string) error {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM employee WHERE employeeid = $1", employeeID).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("employee not found")
	}
	return nil
}

func (r *accountRepository) GetDB() *sql.DB {
	return r.db
}

func (r *accountRepository) UpdateBalance(accountID string, newBalance float64) error {
	fmt.Println("UpdateBalance: ", newBalance)
	fmt.Println("AccountID: ", accountID)
	_, err := r.db.Exec(`
		UPDATE bankaccount 
		SET balance = $1
		WHERE accountid = $2
	`, newBalance, accountID)
	return err
}

// GetTotalAccounts lấy tổng số tài khoản trên hệ thống (bao gồm tất cả các loại tài khoản)
func (r *accountRepository) GetTotalAccounts() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM bankaccount").Scan(&count)
	return count, err
}

// GetTotalCreditDebt lấy tổng số nợ tín dụng trên hệ thống (bao gồm tất cả các loại tài khoản)
func (r *accountRepository) GetTotalCreditDebt() (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow(`
		SELECT COALESCE(SUM(balance), 0) 
		FROM bankaccount 
		WHERE accounttypecode IN ('credit', 'loan') AND balance > 0
	`).Scan(&total)
	if err != nil {
		return 0, err
	}
	if total.Valid {
		return total.Float64, nil
	}
	return 0, nil
}

// GetTotalDeposits lấy tổng số tiền gửi trên hệ thống (bao gồm tất cả các loại tài khoản)
func (r *accountRepository) GetTotalDeposits() (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow(`
		SELECT COALESCE(SUM(balance), 0) 
		FROM bankaccount 
		WHERE accounttypecode IN ('debit', 'saving') AND balance > 0
	`).Scan(&total)
	if err != nil {
		return 0, err
	}
	if total.Valid {
		return total.Float64, nil
	}
	return 0, nil
}

// CreditAccountReport thông tin tài khoản tín dụng cho báo cáo
type CreditAccountReport struct {
	AccountID       string  `json:"account_id" db:"accountid"`
	CustomerName    string  `json:"customer_name" db:"customername"`
	BranchName      string  `json:"branch_name" db:"branchname"`
	CreditLimit     float64 `json:"credit_limit" db:"creditlimit"`
	CurrentDebt     float64 `json:"current_debt" db:"currentdebt"`
	AvailableCredit float64 `json:"available_credit" db:"availablecredit"`
}

// InterestSummary tổng kết lãi suất
type InterestSummary struct {
	TotalInterestEarned  float64 `json:"total_interest_earned" db:"total_interest_earned"`
	TotalInterestPaid    float64 `json:"total_interest_paid" db:"total_interest_paid"`
	NetInterestIncome    float64 `json:"net_interest_income" db:"net_interest_income"`
	IndividualInterest   float64 `json:"individual_interest" db:"individual_interest"`
	OrganizationInterest float64 `json:"organization_interest" db:"organization_interest"`
}

// GetCreditAccountsReport lấy danh sách tài khoản tín dụng sắp xếp theo nợ giảm dần
func (r *accountRepository) GetCreditAccountsReport() ([]CreditAccountReport, error) {
	query := `
		SELECT 
			ba.accountid,
			c.name as customername,
			b.branch_name as branchname,
			ba.creditlimit,
			ba.currentdebt,
			ba.creditlimit - ba.currentdebt as availablecredit
		FROM BankAccount ba
		JOIN Customer c ON ba.customerid = c.customerid
		JOIN Branch b ON ba.branchid = b.branchid
		WHERE ba.accounttypecode = 'credit' AND ba.currentdebt > 0
		ORDER BY ba.currentdebt DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []CreditAccountReport
	for rows.Next() {
		var account CreditAccountReport
		err := rows.Scan(
			&account.AccountID,
			&account.CustomerName,
			&account.BranchName,
			&account.CreditLimit,
			&account.CurrentDebt,
			&account.AvailableCredit,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

// GetInterestSummary tính tổng lãi suất thu và chi trong tháng
func (r *accountRepository) GetInterestSummary(month, year int) (InterestSummary, error) {
	var summary InterestSummary

	// Tính lãi thu từ tài khoản vay và tín dụng (currentdebt > 0)
	err := r.db.QueryRow(`
		SELECT COALESCE(SUM(currentdebt * 0.12 / 12), 0) as total_interest_earned
		FROM BankAccount 
		WHERE accounttypecode IN ('credit', 'loan') AND currentdebt > 0
	`).Scan(&summary.TotalInterestEarned)
	if err != nil {
		return summary, err
	}

	// Tính lãi phải trả cho tài khoản gửi tiền cá nhân
	err = r.db.QueryRow(`
		SELECT COALESCE(SUM(ba.balance * 0.05 / 12), 0) as individual_interest
		FROM BankAccount ba
		JOIN Customer c ON ba.customerid = c.customerid
		WHERE ba.accounttypecode IN ('debit', 'saving') 
		AND ba.balance > 0 
		AND c.customertype = 'individual'
	`).Scan(&summary.IndividualInterest)
	if err != nil {
		return summary, err
	}

	// Tính lãi phải trả cho tài khoản gửi tiền doanh nghiệp
	err = r.db.QueryRow(`
		SELECT COALESCE(SUM(ba.balance * 0.03 / 12), 0) as organization_interest
		FROM BankAccount ba
		JOIN Customer c ON ba.customerid = c.customerid
		WHERE ba.accounttypecode IN ('debit', 'saving') 
		AND ba.balance > 0 
		AND c.customertype = 'organization'
	`).Scan(&summary.OrganizationInterest)
	if err != nil {
		return summary, err
	}

	// Tổng lãi phải trả
	summary.TotalInterestPaid = summary.IndividualInterest + summary.OrganizationInterest

	// Lợi nhuận lãi suất ròng
	summary.NetInterestIncome = summary.TotalInterestEarned - summary.TotalInterestPaid

	return summary, nil
}
