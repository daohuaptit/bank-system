package models

import (
	"database/sql"
	"time"
)

type EmployeeCommission struct {
	EmployeeID       string    `json:"employee_id" db:"employeeid"`
	MonthYear        time.Time `json:"month_year" db:"monthyear"`
	CommissionAmount float64   `json:"commission_amount" db:"commissionamount"`
}

type EmployeeCommissionWithDetails struct {
	EmployeeCommission
	EmployeeName string  `json:"employee_name" db:"employeename"`
	BranchName   string  `json:"branch_name" db:"branchname"`
	BaseSalary   float64 `json:"base_salary" db:"basesalary"`
	TotalSalary  float64 `json:"total_salary" db:"totalsalary"`
}

type EmployeeTransactionDetail struct {
	AccountID        string    `json:"account_id" db:"accountid"`
	AccountType      string    `json:"account_type" db:"accounttype"`
	OpenDate         time.Time `json:"open_date" db:"opendate"`
	InitialAmount    float64   `json:"initial_amount" db:"initialamount"`
	CommissionEarned float64   `json:"commission_earned" db:"commissionearned"`
	CommissionType   string    `json:"commission_type" db:"commissiontype"`
}

type CommissionRepository interface {
	GetByEmployeeAndMonth(employeeID string, month, year int) (*EmployeeCommission, error)
	GetByEmployee(employeeID string) ([]EmployeeCommission, error)
	GetAllByMonth(month, year int) ([]EmployeeCommissionWithDetails, error)
	GetAll() ([]EmployeeCommissionWithDetails, error)
	Create(commission *EmployeeCommission) error
	Update(commission *EmployeeCommission) error
	Delete(employeeID string, monthYear time.Time) error
	GetTotalSalaryByMonth(month, year int) (float64, error)
	GetEmployeeTransactionDetails(employeeID string, month, year int) ([]EmployeeTransactionDetail, error)
}

type commissionRepository struct {
	db *sql.DB
}

func NewCommissionRepository(db *sql.DB) CommissionRepository {
	return &commissionRepository{db: db}
}

func (r *commissionRepository) GetByEmployeeAndMonth(employeeID string, month, year int) (*EmployeeCommission, error) {
	query := `
		SELECT 
			$1 as employeeid,
			DATE_TRUNC('month', MAKE_DATE($3, $2, 1)) as monthyear,
			COALESCE(SUM(
				CASE 
					WHEN ba.accounttypecode = 'credit' THEN 500000
					WHEN ba.accounttypecode IN ('debit', 'saving') THEN COALESCE(ba.balance, 0) * 0.01
					WHEN ba.accounttypecode = 'loan' THEN COALESCE(ba.balance, 0) * 0.0005
					ELSE 0
				END
			), 0) as commissionamount
		FROM bankaccount ba
		WHERE ba.openingemployeeid = $1
			AND EXTRACT(MONTH FROM ba.opendate) = $2 
			AND EXTRACT(YEAR FROM ba.opendate) = $3
	`

	var commission EmployeeCommission
	err := r.db.QueryRow(query, employeeID, month, year).Scan(
		&commission.EmployeeID,
		&commission.MonthYear,
		&commission.CommissionAmount,
	)

	if err != nil {
		return nil, err
	}

	return &commission, nil
}

func (r *commissionRepository) GetByEmployee(employeeID string) ([]EmployeeCommission, error) {
	query := `
		SELECT employeeid, monthyear, commissionamount
		FROM employeecommission 
		WHERE employeeid = $1
		ORDER BY monthyear DESC
	`

	rows, err := r.db.Query(query, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commissions []EmployeeCommission
	for rows.Next() {
		var commission EmployeeCommission
		err := rows.Scan(
			&commission.EmployeeID,
			&commission.MonthYear,
			&commission.CommissionAmount,
		)
		if err != nil {
			return nil, err
		}
		commissions = append(commissions, commission)
	}

	return commissions, nil
}

func (r *commissionRepository) GetAllByMonth(month, year int) ([]EmployeeCommissionWithDetails, error) {
	query := `
		SELECT 
			e.employeeid, 
			e.name as employeename, 
			b.Branch_name as branchname, 
			e.basesalary,
			COALESCE(commission_summary.total_commission, 0) as commissionamount,
			(e.basesalary + COALESCE(commission_summary.total_commission, 0)) as totalsalary
		FROM employee e
		JOIN branch b ON e.branchid = b.branchid
		LEFT JOIN (
			SELECT 
				ba.openingemployeeid,
				SUM(
					CASE 
						WHEN ba.accounttypecode = 'credit' THEN 500000
						WHEN ba.accounttypecode IN ('debit', 'saving') THEN COALESCE(ba.balance, 0) * 0.01
						WHEN ba.accounttypecode = 'loan' THEN COALESCE(ba.balance, 0) * 0.0005
						ELSE 0
					END
				) as total_commission
			FROM bankaccount ba
			WHERE EXTRACT(MONTH FROM ba.opendate) = $1 
				AND EXTRACT(YEAR FROM ba.opendate) = $2
			GROUP BY ba.openingemployeeid
		) commission_summary ON e.employeeid = commission_summary.openingemployeeid
		ORDER BY totalsalary DESC
	`

	rows, err := r.db.Query(query, month, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commissions []EmployeeCommissionWithDetails
	for rows.Next() {
		var commission EmployeeCommissionWithDetails
		err := rows.Scan(
			&commission.EmployeeID,
			&commission.EmployeeName,
			&commission.BranchName,
			&commission.BaseSalary,
			&commission.CommissionAmount,
			&commission.TotalSalary,
		)
		if err != nil {
			return nil, err
		}
		commissions = append(commissions, commission)
	}

	return commissions, nil
}

func (r *commissionRepository) GetAll() ([]EmployeeCommissionWithDetails, error) {
	query := `
		SELECT e.employeeid, e.name as employeename, b.Branch_name as branchname, e.basesalary,
		       COALESCE(ec.commissionamount, 0) as commissionamount,
		       (e.basesalary + COALESCE(ec.commissionamount, 0)) as totalsalary
		FROM employee e
		JOIN branch b ON e.branchid = b.branchid
		LEFT JOIN employeecommission ec ON e.employeeid = ec.employeeid
		ORDER BY ec.monthyear DESC, totalsalary DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commissions []EmployeeCommissionWithDetails
	for rows.Next() {
		var commission EmployeeCommissionWithDetails
		err := rows.Scan(
			&commission.EmployeeID,
			&commission.EmployeeName,
			&commission.BranchName,
			&commission.BaseSalary,
			&commission.CommissionAmount,
			&commission.TotalSalary,
		)
		if err != nil {
			return nil, err
		}
		commissions = append(commissions, commission)
	}

	return commissions, nil
}

func (r *commissionRepository) Create(commission *EmployeeCommission) error {
	query := `
		INSERT INTO employeecommission (employeeid, monthyear, commissionamount)
		VALUES ($1, $2, $3)
		ON CONFLICT (employeeid, monthyear) 
		DO UPDATE SET commissionamount = EXCLUDED.commissionamount
	`

	_, err := r.db.Exec(query,
		commission.EmployeeID,
		commission.MonthYear,
		commission.CommissionAmount,
	)

	return err
}

func (r *commissionRepository) Update(commission *EmployeeCommission) error {
	query := `
		UPDATE employeecommission 
		SET commissionamount = $3
		WHERE employeeid = $1 AND monthyear = $2
	`

	_, err := r.db.Exec(query,
		commission.EmployeeID,
		commission.MonthYear,
		commission.CommissionAmount,
	)

	return err
}

func (r *commissionRepository) Delete(employeeID string, monthYear time.Time) error {
	query := `DELETE FROM employeecommission WHERE employeeid = $1 AND monthyear = $2`
	_, err := r.db.Exec(query, employeeID, monthYear)
	return err
}

func (r *commissionRepository) GetTotalSalaryByMonth(month, year int) (float64, error) {
	query := `
		SELECT SUM(
			e.basesalary + COALESCE(commission_summary.total_commission, 0)
		) as totalsalary
		FROM employee e
		LEFT JOIN (
			SELECT 
				ba.openingemployeeid,
				SUM(
					CASE 
						WHEN ba.accounttypecode = 'credit' THEN 500000
						WHEN ba.accounttypecode IN ('debit', 'saving') THEN COALESCE(ba.balance, 0) * 0.01
						WHEN ba.accounttypecode = 'loan' THEN COALESCE(ba.balance, 0) * 0.0005
						ELSE 0
					END
				) as total_commission
			FROM bankaccount ba
			WHERE EXTRACT(MONTH FROM ba.opendate) = $1 
				AND EXTRACT(YEAR FROM ba.opendate) = $2
			GROUP BY ba.openingemployeeid
		) commission_summary ON e.employeeid = commission_summary.openingemployeeid
	`

	var totalSalary sql.NullFloat64
	err := r.db.QueryRow(query, month, year).Scan(&totalSalary)
	if err != nil {
		return 0, err
	}

	if totalSalary.Valid {
		return totalSalary.Float64, nil
	}
	return 0, nil
}

func (r *commissionRepository) GetEmployeeTransactionDetails(employeeID string, month, year int) ([]EmployeeTransactionDetail, error) {
	query := `
		SELECT 
			ba.accountid,
			ba.accounttypecode as accounttype,
			ba.opendate,
			COALESCE(ba.balance, 0) as initialamount,
			CASE 
				WHEN ba.accounttypecode = 'credit' THEN 500000
				WHEN ba.accounttypecode IN ('debit', 'saving') THEN COALESCE(ba.balance, 0) * 0.01
				WHEN ba.accounttypecode = 'loan' THEN COALESCE(ba.balance, 0) * 0.0005
				ELSE 0
			END as commissionearned,
			CASE 
				WHEN ba.accounttypecode = 'credit' THEN 'Tài khoản tín dụng (+500,000 VND)'
				WHEN ba.accounttypecode IN ('debit', 'saving') THEN 'Tài khoản gửi tiền (+1% số tiền gửi)'
				WHEN ba.accounttypecode = 'loan' THEN 'Tài khoản vay (+0.05% số tiền vay)'
				ELSE 'Không có hoa hồng'
			END as commissiontype
		FROM bankaccount ba
		WHERE ba.openingemployeeid = $1
			AND EXTRACT(MONTH FROM ba.opendate) = $2
			AND EXTRACT(YEAR FROM ba.opendate) = $3
		ORDER BY ba.opendate DESC
	`

	rows, err := r.db.Query(query, employeeID, month, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []EmployeeTransactionDetail
	for rows.Next() {
		var detail EmployeeTransactionDetail
		err := rows.Scan(
			&detail.AccountID,
			&detail.AccountType,
			&detail.OpenDate,
			&detail.InitialAmount,
			&detail.CommissionEarned,
			&detail.CommissionType,
		)
		if err != nil {
			return nil, err
		}
		details = append(details, detail)
	}

	return details, nil
}
