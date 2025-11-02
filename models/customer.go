// models/customer.go
package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// === Các struct cơ bản ===
type Customer struct {
	CustomerID string `json:"customer_id" db:"customerid"`
	Name       string `json:"name" db:"name"`
	Type       string `json:"type" db:"customertype"` // individual | organization
	Email      string `json:"email" db:"email"`
	Address    string `json:"address" db:"address"`
	BranchID   string `json:"branch_id" db:"branchid"`
}

type IndividualCustomer struct {
	CustomerID  string    `json:"customer_id" db:"customerid"`
	IDNumber    string    `json:"id_number" db:"idcardnumber"`
	DateOfBirth time.Time `json:"date_of_birth" db:"dob"`
	Job         string    `json:"job" db:"occupation"`
}

type OrganizationCustomer struct {
	CustomerID      string    `json:"customer_id" db:"customerid"`
	TaxNumber       string    `json:"tax_number" db:"taxid"`
	Industry        string    `json:"industry" db:"industry"`
	DateEstablished time.Time `json:"date_established" db:"dateestablished"`
}

// === CustomerWithDetails: Embedded struct để truy cập trực tiếp field ===
type CustomerWithDetails struct {
	Customer                           // ✅ Embedded → có thể dùng c.CustomerID, c.Name, ...
	Individual   *IndividualCustomer   `json:"individual,omitempty"`
	Organization *OrganizationCustomer `json:"organization,omitempty"`
	Phones       []string              `json:"phones"`
}

// === Hỗ trợ thêm nếu cần chi nhánh ===
type CustomerWithBranch struct {
	Customer
	BranchName string `json:"branch_name"`
}

// === Repository Interface ===
type CustomerRepository interface {
	GetAll() ([]CustomerWithDetails, error)
	GetByID(id string) (*CustomerWithDetails, error)
	Create(customer *CustomerWithDetails) error
	Update(customer *CustomerWithDetails) error
	Delete(id string) error
	Search(query string, customerType string) ([]CustomerWithDetails, error)
	GetCustomerTypeDistribution() ([]CustomerTypeData, error)
	GetTopCustomersByDeposits(limit int) ([]TopCustomerReport, error)
}

type CustomerTypeData struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// TopCustomerReport thông tin khách hàng có tiền gửi nhiều nhất
type TopCustomerReport struct {
	CustomerID    string  `json:"customer_id" db:"customerid"`
	CustomerName  string  `json:"customer_name" db:"customername"`
	CustomerType  string  `json:"customer_type" db:"customertype"`
	BranchName    string  `json:"branch_name" db:"branchname"`
	TotalDeposits float64 `json:"total_deposits" db:"totaldeposits"`
	AccountCount  int     `json:"account_count" db:"accountcount"`
}

// === Implementation ===
type customerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) CustomerRepository {
	return &customerRepository{db: db}
}

// GetAll lấy tất cả khách hàng + thông tin cá nhân/tổ chức + số điện thoại
func (r *customerRepository) GetAll() ([]CustomerWithDetails, error) {
	query := `
		SELECT 
			c.customerid,
			c.name,
			c.customertype,
			c.email,
			c.address,
			c.branchid,
			ic.dob,
			ic.idcardnumber,
			ic.occupation,
			oc.taxid,
			oc.industry,
			oc.dateestablished,
			COALESCE(array_agg(cp.phone) FILTER (WHERE cp.phone IS NOT NULL), '{}') AS phones
		FROM customer c
		LEFT JOIN individualcustomer ic ON c.customerid = ic.customerid
		LEFT JOIN organizationcustomer oc ON c.customerid = oc.customerid
		LEFT JOIN customer_phone cp ON c.customerid = cp.customerid
		GROUP BY 
			c.customerid, c.name, c.customertype, c.email, c.address, c.branchid,
			ic.dob, ic.idcardnumber, ic.occupation,
			oc.taxid, oc.industry, oc.dateestablished
		ORDER BY c.name
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []CustomerWithDetails
	for rows.Next() {
		var cust Customer
		var dob sql.NullTime
		var idCardNum sql.NullString
		var occupation sql.NullString
		var taxID sql.NullString
		var industry sql.NullString
		var dateEst sql.NullTime
		var phoneArray []sql.NullString

		err := rows.Scan(
			&cust.CustomerID,
			&cust.Name,
			&cust.Type,
			&cust.Email,
			&cust.Address,
			&cust.BranchID,
			&dob,
			&idCardNum,
			&occupation,
			&taxID,
			&industry,
			&dateEst,
			pq.Array(&phoneArray),
		)
		if err != nil {
			return nil, fmt.Errorf("lỗi scan dòng: %w", err)
		}

		var individual *IndividualCustomer
		if dob.Valid || idCardNum.Valid || occupation.Valid {
			individual = &IndividualCustomer{
				CustomerID:  cust.CustomerID,
				DateOfBirth: dob.Time,
				IDNumber:    idCardNum.String,
				Job:         occupation.String,
			}
		}

		var organization *OrganizationCustomer
		if taxID.Valid || industry.Valid || dateEst.Valid {
			organization = &OrganizationCustomer{
				CustomerID:      cust.CustomerID,
				TaxNumber:       taxID.String,
				Industry:        industry.String,
				DateEstablished: dateEst.Time,
			}
		}

		var phones []string
		for _, p := range phoneArray {
			if p.Valid && p.String != "" {
				phones = append(phones, p.String)
			}
		}

		customers = append(customers, CustomerWithDetails{
			Customer:     cust,
			Individual:   individual,
			Organization: organization,
			Phones:       phones,
		})
	}

	return customers, nil
}

// GetByID lấy chi tiết khách hàng theo ID
func (r *customerRepository) GetByID(id string) (*CustomerWithDetails, error) {
	query := `
		SELECT 
			c.customerid, c.name, c.customertype, c.email, c.address, c.branchid,
			ic.dob, ic.idcardnumber, ic.occupation,
			oc.taxid, oc.industry, oc.dateestablished,
			COALESCE(array_agg(cp.phone) FILTER (WHERE cp.phone IS NOT NULL), '{}') AS phones
		FROM customer c
		LEFT JOIN individualcustomer ic ON c.customerid = ic.customerid
		LEFT JOIN organizationcustomer oc ON c.customerid = oc.customerid
		LEFT JOIN customer_phone cp ON c.customerid = cp.customerid
		WHERE c.customerid = $1
		GROUP BY 
			c.customerid, c.name, c.customertype, c.email, c.address, c.branchid,
			ic.dob, ic.idcardnumber, ic.occupation,
			oc.taxid, oc.industry, oc.dateestablished
	`

	var c CustomerWithDetails
	var dob sql.NullTime
	var idCardNum sql.NullString
	var occupation sql.NullString
	var taxID sql.NullString
	var industry sql.NullString
	var dateEst sql.NullTime
	var phoneArray []sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&c.CustomerID,
		&c.Name,
		&c.Type,
		&c.Email,
		&c.Address,
		&c.BranchID,
		&dob,
		&idCardNum,
		&occupation,
		&taxID,
		&industry,
		&dateEst,
		pq.Array(&phoneArray),
	)
	if err != nil {
		return nil, err
	}

	if c.Type == "individual" && (dob.Valid || idCardNum.Valid || occupation.Valid) {
		c.Individual = &IndividualCustomer{
			CustomerID:  c.CustomerID,
			DateOfBirth: dob.Time,
			IDNumber:    idCardNum.String,
			Job:         occupation.String,
		}
	}

	if c.Type == "organization" && (taxID.Valid || industry.Valid || dateEst.Valid) {
		c.Organization = &OrganizationCustomer{
			CustomerID:      c.CustomerID,
			TaxNumber:       taxID.String,
			Industry:        industry.String,
			DateEstablished: dateEst.Time,
		}
	}

	for _, p := range phoneArray {
		if p.Valid && p.String != "" {
			c.Phones = append(c.Phones, p.String)
		}
	}

	return &c, nil
}

// Create tạo khách hàng mới
func (r *customerRepository) Create(customer *CustomerWithDetails) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO customer (customerid, name, customertype, email, address, branchid)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, customer.CustomerID, customer.Name, customer.Type, customer.Email, customer.Address, customer.BranchID)
	if err != nil {
		return err
	}

	if customer.Type == "individual" && customer.Individual != nil {
		_, err = tx.Exec(`
			INSERT INTO individualcustomer (customerid, idcardnumber, dob, occupation)
			VALUES ($1, $2, $3, $4)
		`, customer.CustomerID, customer.Individual.IDNumber, customer.Individual.DateOfBirth, customer.Individual.Job)
	} else if customer.Type == "organization" && customer.Organization != nil {
		_, err = tx.Exec(`
			INSERT INTO organizationcustomer (customerid, taxid, industry, dateestablished)
			VALUES ($1, $2, $3, $4)
		`, customer.CustomerID, customer.Organization.TaxNumber, customer.Organization.Industry, customer.Organization.DateEstablished)
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Update cập nhật thông tin khách hàng
func (r *customerRepository) Update(customer *CustomerWithDetails) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE customer 
		SET name = $2, customertype = $3, email = $4, address = $5, branchid = $6
		WHERE customerid = $1
	`, customer.CustomerID, customer.Name, customer.Type, customer.Email, customer.Address, customer.BranchID)
	if err != nil {
		return err
	}

	if customer.Type == "individual" && customer.Individual != nil {
		_, err = tx.Exec(`
			UPDATE individualcustomer 
			SET idcardnumber = $2, dob = $3, occupation = $4
			WHERE customerid = $1
		`, customer.CustomerID, customer.Individual.IDNumber, customer.Individual.DateOfBirth, customer.Individual.Job)
	} else if customer.Type == "organization" && customer.Organization != nil {
		_, err = tx.Exec(`
			UPDATE organizationcustomer 
			SET taxid = $2, industry = $3, dateestablished = $4
			WHERE customerid = $1
		`, customer.CustomerID, customer.Organization.TaxNumber, customer.Organization.Industry, customer.Organization.DateEstablished)
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Delete xóa khách hàng
func (r *customerRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM customer WHERE customerid = $1", id)
	return err
}

// Search tìm kiếm khách hàng
func (r *customerRepository) Search(query string, customerType string) ([]CustomerWithDetails, error) {
	sqlQuery := `
		SELECT 
			c.customerid, c.name, c.customertype, c.email, c.address, c.branchid,
			ic.dob, ic.idcardnumber, ic.occupation,
			oc.taxid, oc.industry, oc.dateestablished,
			COALESCE(array_agg(cp.phone) FILTER (WHERE cp.phone IS NOT NULL), '{}') AS phones
		FROM customer c
		LEFT JOIN individualcustomer ic ON c.customerid = ic.customerid
		LEFT JOIN organizationcustomer oc ON c.customerid = oc.customerid
		LEFT JOIN customer_phone cp ON c.customerid = cp.customerid
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	if query != "" {
		sqlQuery += ` AND (c.name ILIKE $` + fmt.Sprintf("%d", argIndex) + ` OR c.email ILIKE $` + fmt.Sprintf("%d", argIndex) + `)`
		args = append(args, "%"+query+"%")
		argIndex++
	}

	if customerType != "" {
		sqlQuery += ` AND c.customertype = $` + fmt.Sprintf("%d", argIndex)
		args = append(args, customerType)
		argIndex++
	}

	sqlQuery += ` GROUP BY
			c.customerid, c.name, c.customertype, c.email, c.address, c.branchid,
			ic.dob, ic.idcardnumber, ic.occupation,
			oc.taxid, oc.industry, oc.dateestablished
		ORDER BY c.name DESC`

	rows, err := r.db.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []CustomerWithDetails
	for rows.Next() {
		var c CustomerWithDetails
		var dob sql.NullTime
		var idCardNum sql.NullString
		var occupation sql.NullString
		var taxID sql.NullString
		var industry sql.NullString
		var dateEst sql.NullTime
		var phoneArray []sql.NullString

		err := rows.Scan(
			&c.CustomerID,
			&c.Name,
			&c.Type,
			&c.Email,
			&c.Address,
			&c.BranchID,
			&dob,
			&idCardNum,
			&occupation,
			&taxID,
			&industry,
			&dateEst,
			pq.Array(&phoneArray),
		)
		if err != nil {
			return nil, err
		}

		if c.Type == "individual" && (dob.Valid || idCardNum.Valid || occupation.Valid) {
			c.Individual = &IndividualCustomer{
				CustomerID:  c.CustomerID,
				DateOfBirth: dob.Time,
				IDNumber:    idCardNum.String,
				Job:         occupation.String,
			}
		}

		if c.Type == "organization" && (taxID.Valid || industry.Valid || dateEst.Valid) {
			c.Organization = &OrganizationCustomer{
				CustomerID:      c.CustomerID,
				TaxNumber:       taxID.String,
				Industry:        industry.String,
				DateEstablished: dateEst.Time,
			}
		}

		for _, p := range phoneArray {
			if p.Valid && p.String != "" {
				c.Phones = append(c.Phones, p.String)
			}
		}

		customers = append(customers, c)
	}

	return customers, nil
}

func (r *customerRepository) GetCustomerTypeDistribution() ([]CustomerTypeData, error) {
	query := `
		SELECT 
			CASE 
				WHEN customertype = 'individual' THEN 'Khách hàng Cá nhân'
				WHEN customertype = 'organization' THEN 'Khách hàng Doanh nghiệp'
				ELSE 'Khác'
			END as type,
			COUNT(*) as count
		FROM customer 
		GROUP BY customertype
		ORDER BY count DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []CustomerTypeData
	for rows.Next() {
		var item CustomerTypeData
		err := rows.Scan(&item.Type, &item.Count)
		if err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, nil
}

// GetTopCustomersByDeposits lấy top khách hàng có tổng tiền gửi nhiều nhất
func (r *customerRepository) GetTopCustomersByDeposits(limit int) ([]TopCustomerReport, error) {
	query := `
		SELECT 
			c.customerid,
			c.name as customername,
			c.customertype,
			b.branch_name as branchname,
			COALESCE(SUM(ba.balance), 0) as totaldeposits,
			COUNT(ba.accountid) as accountcount
		FROM Customer c
		JOIN Branch b ON c.branchid = b.branchid
		LEFT JOIN BankAccount ba ON c.customerid = ba.customerid 
			AND ba.accounttypecode IN ('debit', 'saving') 
			AND ba.balance > 0
		GROUP BY c.customerid, c.name, c.customertype, b.branch_name
		HAVING COALESCE(SUM(ba.balance), 0) > 0
		ORDER BY totaldeposits DESC
		LIMIT $1
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []TopCustomerReport
	for rows.Next() {
		var customer TopCustomerReport
		err := rows.Scan(
			&customer.CustomerID,
			&customer.CustomerName,
			&customer.CustomerType,
			&customer.BranchName,
			&customer.TotalDeposits,
			&customer.AccountCount,
		)
		if err != nil {
			return nil, err
		}
		customers = append(customers, customer)
	}

	return customers, nil
}
