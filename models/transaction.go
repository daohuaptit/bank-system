// models/transaction.go
package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Transaction struct {
	TransactionID   string    `json:"transaction_id" db:"transactionid"`
	TransactionType string    `json:"transaction_type" db:"transactiontype"`
	Amount          float64   `json:"amount" db:"amount"`
	Date            time.Time `json:"date" db:"date"`
	State           string    `json:"state" db:"state"`
	Description     string    `json:"description" db:"description"`
	AccountID       string    `json:"account_id" db:"accountid"`
	EmployeeID      string    `json:"employee_id" db:"employeeid"`
	FromAccountID   *string   `json:"from_account_id" db:"fromaccountid"`
}

type TransactionWithDetails struct {
	Transaction
	AccountName  string `json:"account_name"`
	EmployeeName string `json:"employee_name"`
	CustomerName string `json:"customer_name"`
	BranchName   string `json:"branch_name"`
}

type TransactionMonthData struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

type TransactionRepository interface {
	GetAll() ([]TransactionWithDetails, error)
	GetByID(id string) (*TransactionWithDetails, error)
	Create(transaction *Transaction) error
	GetByAccount(accountID string) ([]TransactionWithDetails, error)
	GetByCustomer(customerID string) ([]TransactionWithDetails, error)
	GetByEmployee(employeeID string) ([]TransactionWithDetails, error)
	GetByDateRange(startDate, endDate time.Time) ([]TransactionWithDetails, error)
	GetByType(transactionType string) ([]TransactionWithDetails, error)
	GetAllWithPagination(page, pageSize int) ([]TransactionWithDetails, int, error)
	SearchTransactionsWithPagination(searchQuery, transactionType, state, startDate, endDate string, page, pageSize int) ([]TransactionWithDetails, int, error)
	GetTransactionCountByMonth(months int) ([]TransactionMonthData, error)
}

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) GetAll() ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) GetAllWithPagination(page, pageSize int) ([]TransactionWithDetails, int, error) {
	// Get total count
	var totalCount int
	err := r.db.QueryRow("SELECT COUNT(*) FROM transaction").Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		ORDER BY t.date DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, t)
	}

	return transactions, totalCount, nil
}

func (r *transactionRepository) GetByID(id string) (*TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE t.transactionid = $1
	`

	var t TransactionWithDetails
	err := r.db.QueryRow(query, id).Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
		&t.AccountID, &t.EmployeeID, &t.FromAccountID,
		&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *transactionRepository) GetByAccount(accountID string) ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE t.accountid = $1
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) GetByCustomer(customerID string) ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE ba.customerid = $1
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) GetByEmployee(employeeID string) ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE t.employeeid = $1
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) GetByDateRange(startDate, endDate time.Time) ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE t.date >= $1 AND t.date <= $2
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) GetByType(transactionType string) ([]TransactionWithDetails, error) {
	query := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE t.transactiontype = $1
		ORDER BY t.date DESC
	`

	rows, err := r.db.Query(query, transactionType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *transactionRepository) SearchTransactionsWithPagination(searchQuery, transactionType, state, startDate, endDate string, page, pageSize int) ([]TransactionWithDetails, int, error) {
	// Build count query
	countQuery := `
		SELECT COUNT(*)
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE 1=1
	`

	// Build search query
	searchQuerySQL := `
		SELECT t.transactionid, t.transactiontype, t.amount, t.date, t.state, t.description,
		       t.accountid, t.employeeid, t.fromaccountid,
		       ba.accountid as account_name, e.name as employee_name, c.name as customer_name,
		       b.Branch_name as branch_name
		FROM transaction t
		LEFT JOIN bankaccount ba ON t.accountid = ba.accountid
		LEFT JOIN employee e ON t.employeeid = e.employeeid
		LEFT JOIN customer c ON ba.customerid = c.customerid
		LEFT JOIN branch b ON ba.branchid = b.branchid
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	// Add search conditions
	if searchQuery != "" {
		condition := fmt.Sprintf(" AND (t.transactionid ILIKE $%d OR c.name ILIKE $%d OR t.description ILIKE $%d)", argIndex, argIndex, argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, "%"+searchQuery+"%")
		argIndex++
	}

	if transactionType != "" {
		condition := fmt.Sprintf(" AND t.transactiontype = $%d", argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, transactionType)
		argIndex++
	}

	if state != "" {
		condition := fmt.Sprintf(" AND t.state = $%d", argIndex)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, state)
		argIndex++
	}

	// Add date range conditions
	if startDate != "" && endDate != "" {
		condition := fmt.Sprintf(" AND t.date >= $%d AND t.date <= $%d", argIndex, argIndex+1)
		countQuery += condition
		searchQuerySQL += condition
		args = append(args, startDate, endDate)
		argIndex += 2
	}

	// Get total count
	var totalCount int
	err := r.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Calculate offset and add pagination
	offset := (page - 1) * pageSize
	searchQuerySQL += " ORDER BY t.date DESC LIMIT $" + fmt.Sprintf("%d", argIndex) + " OFFSET $" + fmt.Sprintf("%d", argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(searchQuerySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []TransactionWithDetails
	for rows.Next() {
		var t TransactionWithDetails
		err := rows.Scan(&t.TransactionID, &t.TransactionType, &t.Amount, &t.Date, &t.State, &t.Description,
			&t.AccountID, &t.EmployeeID, &t.FromAccountID,
			&t.AccountName, &t.EmployeeName, &t.CustomerName, &t.BranchName)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, t)
	}

	return transactions, totalCount, nil
}

func (r *transactionRepository) Create(transaction *Transaction) error {
	_, err := r.db.Exec(`
		INSERT INTO transaction (transactionid, transactiontype, amount, date, state, description, accountid, employeeid, fromaccountid)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, transaction.TransactionID, transaction.TransactionType, transaction.Amount, transaction.Date, transaction.State, transaction.Description,
		transaction.AccountID, transaction.EmployeeID, transaction.FromAccountID)
	return err
}

func (r *transactionRepository) GetTransactionCountByMonth(months int) ([]TransactionMonthData, error) {
	query := `
		SELECT 
			TO_CHAR(date, 'YYYY-MM') as month,
			COUNT(*) as count
		FROM transaction 
		WHERE date >= CURRENT_DATE - INTERVAL '%d months'
		GROUP BY TO_CHAR(date, 'YYYY-MM')
		ORDER BY month DESC
		LIMIT $1
	`

	rows, err := r.db.Query(fmt.Sprintf(query, months), months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []TransactionMonthData
	for rows.Next() {
		var item TransactionMonthData
		err := rows.Scan(&item.Month, &item.Count)
		if err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, nil
}
