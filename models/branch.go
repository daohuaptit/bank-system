// models/branch.go
package models

import (
	"database/sql"
	"fmt"
)

type Branch struct {
	BranchID   string `json:"branch_id" db:"branchid"`
	BranchName string `json:"branch_name" db:"Branch_name"`
	Address    string `json:"address" db:"Address"`
	ManagerID  string `json:"manager_id" db:"ManagerID"`
}

type BranchWithManager struct {
	Branch
	ManagerName   string `json:"manager_name"`
	EmployeeCount int    `json:"employee_count"`
	AccountCount  int    `json:"account_count"`
}

type BranchRepository interface {
	GetAll() ([]BranchWithManager, error)
	GetByID(id string) (*BranchWithManager, error)
	Create(branch *Branch) error
	Update(branch *Branch) error
	Delete(id string) error
	SearchBranches(searchQuery string) ([]BranchWithManager, error)
	GenerateNextBranchID() (string, error)
	CanDeleteBranch(branchID string) (bool, []EmployeeWithBranch, []CustomerWithBranch, error) // Sửa để trả về 3 giá trị
	GetEmployeesByBranch(branchID string) ([]EmployeeWithBranch, error)
	GetCustomersByBranch(branchID string) ([]CustomerWithBranch, error) // Thêm hàm mới
	RemoveManagerFromBranch(branchID string) error                      // Thêm hàm mới
}

type branchRepository struct {
	db *sql.DB
}

func NewBranchRepository(db *sql.DB) BranchRepository {
	return &branchRepository{db: db}
}

// GetAll - Lấy tất cả chi nhánh
func (r *branchRepository) GetAll() ([]BranchWithManager, error) {
	query := `
		SELECT 
			b.branchid,
			b.Branch_name,
			b.Address,
			b.ManagerID,
			COALESCE(m.name, 'Chưa có quản lý') AS manager_name,

			-- Chỉ đếm nhân viên "active"
			(
				SELECT COUNT(*) 
				FROM employee e 
				WHERE e.branchid = b.branchid AND e.status = 'active'
			) AS employee_count,

			(
				SELECT COUNT(*) 
				FROM bankaccount ba 
				WHERE ba.branchid = b.branchid
			) AS account_count

		FROM branch b
		LEFT JOIN employee m ON b.ManagerID = m.employeeid
		ORDER BY b.branchid
	`
	// query := `
	// 	SELECT b.branchid, b.Branch_name, b.Address, b.ManagerID,
	// 	       COALESCE(e.name, 'Chưa có quản lý') as manager_name,
	// 	       COALESCE(emp_count.count, 0) as employee_count,
	// 	       COALESCE(acc_count.count, 0) as account_count
	// 	FROM branch b
	// 	LEFT JOIN employee e ON b.ManagerID = e.employeeid
	// 	LEFT JOIN (
	// 		SELECT branchid, COUNT(*) as count
	// 		FROM employee
	// 		GROUP BY branchid
	// 	) emp_count ON b.branchid = emp_count.branchid
	// 	LEFT JOIN (
	// 		SELECT branchid, COUNT(*) as count
	// 		FROM bankaccount
	// 		GROUP BY branchid
	// 	) acc_count ON b.branchid = acc_count.branchid
	// 	ORDER BY b.branchid
	// `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var branches []BranchWithManager
	for rows.Next() {
		var b BranchWithManager
		var managerID sql.NullString // Sử dụng sql.NullString

		err := rows.Scan(&b.BranchID, &b.BranchName, &b.Address, &managerID,
			&b.ManagerName, &b.EmployeeCount, &b.AccountCount)
		if err != nil {
			return nil, err
		}

		// Gán giá trị ManagerID
		if managerID.Valid {
			b.ManagerID = managerID.String
		} else {
			b.ManagerID = ""
		}

		branches = append(branches, b)
	}

	return branches, nil
}

// GetByID - Lấy chi nhánh theo ID
func (r *branchRepository) GetByID(id string) (*BranchWithManager, error) {
	query := `
		SELECT b.branchid, b.Branch_name, b.Address, b.ManagerID,
		       COALESCE(e.name, 'Chưa có quản lý') as manager_name,
		       COALESCE(emp_count.count, 0) as employee_count,
		       COALESCE(acc_count.count, 0) as account_count
		FROM branch b
		LEFT JOIN employee e ON b.ManagerID = e.employeeid
		LEFT JOIN (
			SELECT branchid, COUNT(*) as count 
			FROM employee 
			GROUP BY branchid
		) emp_count ON b.branchid = emp_count.branchid
		LEFT JOIN (
			SELECT branchid, COUNT(*) as count 
			FROM bankaccount 
			GROUP BY branchid
		) acc_count ON b.branchid = acc_count.branchid
		WHERE b.branchid = $1
	`

	var b BranchWithManager
	var managerID sql.NullString // Sử dụng sql.NullString

	err := r.db.QueryRow(query, id).Scan(&b.BranchID, &b.BranchName, &b.Address, &managerID,
		&b.ManagerName, &b.EmployeeCount, &b.AccountCount)
	if err != nil {
		return nil, err
	}

	// Gán giá trị ManagerID
	if managerID.Valid {
		b.ManagerID = managerID.String
	} else {
		b.ManagerID = ""
	}

	return &b, nil
}

func (r *branchRepository) Create(branch *Branch) error {
	_, err := r.db.Exec(`
		INSERT INTO branch (branchid, Branch_name, Address, ManagerID)
		VALUES ($1, $2, $3, $4)
	`, branch.BranchID, branch.BranchName, branch.Address, branch.ManagerID)
	return err
}

func (r *branchRepository) Update(branch *Branch) error {
	_, err := r.db.Exec(`
		UPDATE branch 
		SET Branch_name = $2, Address = $3, ManagerID = $4
		WHERE branchid = $1
	`, branch.BranchID, branch.BranchName, branch.Address, branch.ManagerID)
	return err
}

func (r *branchRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM branch WHERE branchid = $1`, id)
	return err
}

// SearchBranches - Tìm kiếm chi nhánh
// tìm kiếm chi nhánh theo tên chi nhánh, mã chi nhánh hoặc địa chỉ chi nhánh
// trả về danh sách chi nhánh với thông tin quản lý, số lượng nhân viên và số lượng tài khoản
// ví dụ: [{"branchid": "CN01", "branch_name": "Chi nhánh 1", "address": "123 Đường ABC", "manager_name": "Nguyễn Văn A", "employee_count": 10, "account_count": 100}, {"branchid": "CN02", "branch_name": "Chi nhánh 2", "address": "456 Đường XYZ", "manager_name": "Nguyễn Văn B", "employee_count": 20, "account_count": 200}]
func (r *branchRepository) SearchBranches(searchQuery string) ([]BranchWithManager, error) {

	query := `
		SELECT 
			b.branchid, 
			b.Branch_name, 
			b.Address, 
			b.ManagerID,
			COALESCE(e.name, 'Chưa có quản lý') as manager_name,
			
			-- Correlated Subquery cho Employee Count
			(SELECT COUNT(*) FROM employee emp WHERE emp.branchid = b.branchid) as employee_count,
			
			-- Correlated Subquery cho Account Count
			(SELECT COUNT(*) FROM bankaccount acc WHERE acc.branchid = b.branchid) as account_count
			
		FROM branch b
		LEFT JOIN employee e ON b.ManagerID = e.employeeid
		WHERE 
			b.branchid::text ILIKE $1 OR  -- Chuyển đổi tường minh
			b.Branch_name ILIKE $1 OR 
			b.Address ILIKE $1
		ORDER BY b.branchid
	`
	rows, err := r.db.Query(query, "%"+searchQuery+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var branches []BranchWithManager
	for rows.Next() {
		var b BranchWithManager
		var managerID sql.NullString // Sử dụng sql.NullString

		err := rows.Scan(&b.BranchID, &b.BranchName, &b.Address, &managerID,
			&b.ManagerName, &b.EmployeeCount, &b.AccountCount)
		if err != nil {
			return nil, err
		}

		// Gán giá trị ManagerID
		if managerID.Valid {
			b.ManagerID = managerID.String
		} else {
			b.ManagerID = ""
		}

		branches = append(branches, b)
	}

	return branches, nil
}

// GenerateNextBranchID - Tự động tạo mã chi nhánh mới theo định dạng CN01, CN02, v.v.
func (r *branchRepository) GenerateNextBranchID() (string, error) {
	// Đếm số lượng chi nhánh hiện có
	var count int
	query := `SELECT COUNT(*) FROM branch`

	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return "", fmt.Errorf("lỗi đếm số lượng chi nhánh: %w", err)
	}

	// Tạo mã mới dựa trên số lượng + 1
	nextNumber := count + 1
	newBranchID := fmt.Sprintf("CN%02d", nextNumber)

	return newBranchID, nil
}

// CanDeleteBranch - Kiểm tra xem có thể xóa chi nhánh không và trả về danh sách nhân viên
func (r *branchRepository) CanDeleteBranch(branchID string) (bool, []EmployeeWithBranch, []CustomerWithBranch, error) {
	// Lấy danh sách nhân viên thuộc chi nhánh này
	employees, err := r.GetEmployeesByBranch(branchID)
	if err != nil {
		return false, nil, nil, fmt.Errorf("lỗi truy vấn nhân viên: %w", err)
	}

	// Lấy danh sách khách hàng thuộc chi nhánh này
	customers, err := r.GetCustomersByBranch(branchID)
	if err != nil {
		return false, nil, nil, fmt.Errorf("lỗi truy vấn khách hàng: %w", err)
	}

	// Nếu có nhân viên hoặc khách hàng thì không thể xóa
	if len(employees) > 0 || len(customers) > 0 {
		return false, employees, customers, nil
	}

	// Kiểm tra có tài khoản nào thuộc chi nhánh này không
	var accountCount int
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM bankaccount WHERE branchid = $1
	`, branchID).Scan(&accountCount)

	if err != nil {
		return false, nil, nil, fmt.Errorf("lỗi kiểm tra tài khoản: %w", err)
	}

	if accountCount > 0 {
		return false, employees, customers, fmt.Errorf("không thể xóa chi nhánh vì còn %d tài khoản", accountCount)
	}

	return true, employees, customers, nil
}

// GetEmployeesByBranch - Lấy danh sách nhân viên thuộc chi nhánh
func (r *branchRepository) GetEmployeesByBranch(branchID string) ([]EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.branchid = $1
		ORDER BY e.name
	`

	rows, err := r.db.Query(query, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranch
	for rows.Next() {
		var e EmployeeWithBranch
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.BranchName)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

// GetCustomersByBranch - Lấy danh sách khách hàng thuộc chi nhánh
func (r *branchRepository) GetCustomersByBranch(branchID string) ([]CustomerWithBranch, error) {
	query := `
		SELECT c.customerid, c.name, c.customertype, c.address, c.email, c.branchid,
		       b.Branch_name as branch_name
		FROM customer c
		LEFT JOIN branch b ON c.branchid = b.branchid
		WHERE c.branchid = $1
		ORDER BY c.name
	`

	rows, err := r.db.Query(query, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []CustomerWithBranch
	for rows.Next() {
		var c CustomerWithBranch
		// Tạo biến tạm để scan dữ liệu từ database
		var customerID, name, customerType, address, email, branchID, branchName string

		err := rows.Scan(&customerID, &name, &customerType, &address, &email, &branchID, &branchName)
		if err != nil {
			return nil, err
		}

		// Gán dữ liệu vào struct
		c.CustomerID = customerID
		c.Name = name
		c.Type = customerType
		c.Address = address
		c.Email = email
		c.BranchID = branchID
		c.BranchName = branchName
		// Để trống Phone và CreatedDate vì không có trong database
		//c.Phone = ""
		//c.CreatedDate = time.Time{}

		customers = append(customers, c)
	}

	return customers, nil
}

// RemoveManagerFromBranch - Xóa quản lý khỏi chi nhánh
func (r *branchRepository) RemoveManagerFromBranch(branchID string) error {
	_, err := r.db.Exec(`
		UPDATE branch 
		SET ManagerID = NULL 
		WHERE branchid = $1
	`, branchID)
	return err
}
