// models/employee.go
package models

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Employee struct {
	EmployeeID  string    `json:"employee_id" db:"employeeid"`
	Name        string    `json:"name" db:"name"`
	DateOfBirth time.Time `json:"date_of_birth" db:"dob"`
	Gender      string    `json:"gender" db:"gender"`
	Address     string    `json:"address" db:"address"`
	Position    string    `json:"position" db:"role"`
	HireDate    time.Time `json:"hire_date" db:"dateonboard"`
	Salary      float64   `json:"salary" db:"basesalary"`
	BranchID    string    `json:"branch_id" db:"branchid"`
	Status      string    `json:"status" db:"status"` // Thêm trường Status
}

type EmployeeWithBranch struct {
	Employee
	BranchName string `json:"branch_name"`
}
type EmployeeWithBranchFull struct {
	EmployeeID  string    `json:"employee_id"`
	Name        string    `json:"name"`
	DateOfBirth time.Time `json:"dob"` // or string if not parsed
	Gender      string    `json:"gender"`
	Address     string    `json:"address"`
	Role        string    `json:"role"`
	DateOnboard time.Time `json:"date_onboard"`
	BaseSalary  float64   `json:"base_salary"`
	BranchID    string    `json:"branch_id"`
	Status      string    `json:"status"`
	BranchName  string    `json:"branch_name"`
}

type EmployeeRepository interface {
	GetAll() ([]EmployeeWithBranch, error)
	GetByID(id string) (*EmployeeWithBranch, error)
	GetByIDForSalary(id string) (*EmployeeWithBranch, error)
	Create(employee *Employee) error
	Update(employee *Employee) error
	Delete(id string) error
	GetByBranch(branchID string) ([]EmployeeWithBranchFull, error)
	SearchEmployees(searchQuery, branchID, position string) ([]EmployeeWithBranch, error)
	GetAvailableManagers() ([]EmployeeWithBranch, error)
	GetDistinctPositions() ([]string, error)
	IsManager(employeeID string) (bool, string, error)                                                         // Thêm hàm kiểm tra quản lý
	GetEmployeesForManagerReplacement(branchID string, excludeEmployeeID string) ([]EmployeeWithBranch, error) // Thêm hàm lấy nhân viên thay thế
	UpdateBranchManager(branchID string, newManagerID string) error
}

type employeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) GetAll() ([]EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.status = 'active'
		ORDER BY e.dateonboard DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranch
	for rows.Next() {
		var e EmployeeWithBranch
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

// GetAvailableManagers - Lấy tất cả nhân viên chưa làm quản lý ở chi nhánh nào
func (r *employeeRepository) GetAvailableManagers() ([]EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.status = 'active' AND e.employeeid NOT IN (
			SELECT DISTINCT ManagerID 
			FROM branch 
			WHERE ManagerID IS NOT NULL
		)
		ORDER BY e.name
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranch
	for rows.Next() {
		var e EmployeeWithBranch
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

func (r *employeeRepository) GetByID(id string) (*EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.employeeid = $1 AND e.status = 'active'
	`

	var e EmployeeWithBranch
	err := r.db.QueryRow(query, id).Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
		&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
	if err != nil {
		return nil, err
	}

	return &e, nil
}

func (r *employeeRepository) GetByIDForSalary(id string) (*EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.employeeid = $1
	`

	var e EmployeeWithBranch
	err := r.db.QueryRow(query, id).Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
		&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
	if err != nil {
		return nil, err
	}

	return &e, nil
}

func (r *employeeRepository) Create(employee *Employee) error {
	// Set status mặc định là 'active' nếu chưa có
	if employee.Status == "" {
		employee.Status = "active"
	}

	_, err := r.db.Exec(`
		INSERT INTO employee (employeeid, name, dob, gender, address, role, dateonboard, basesalary, branchid, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, employee.EmployeeID, employee.Name, employee.DateOfBirth, employee.Gender, employee.Address,
		employee.Position, employee.HireDate, employee.Salary, employee.BranchID, employee.Status)
	return err
}

func (r *employeeRepository) Update(employee *Employee) error {
	_, err := r.db.Exec(`
		UPDATE employee 
		SET name = $2, dob = $3, gender = $4, address = $5, 
		    role = $6, basesalary = $7, branchid = $8
		WHERE employeeid = $1
	`, employee.EmployeeID, employee.Name, employee.DateOfBirth, employee.Gender, employee.Address,
		employee.Position, employee.Salary, employee.BranchID)
	return err
}

// SoftDelete - Xóa mềm nhân viên (set status = 'inactive')
func (r *employeeRepository) SoftDelete(id string) error {
	_, err := r.db.Exec("UPDATE employee SET status = 'inactive' WHERE employeeid = $1", id)
	return err
}

// Delete - Giữ nguyên để tương thích, nhưng gọi SoftDelete
func (r *employeeRepository) Delete(id string) error {
	return r.SoftDelete(id)
}

func (r *employeeRepository) GetByBranch(branchID string) ([]EmployeeWithBranchFull, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.branchid = $1 AND e.status = 'active'
		ORDER BY e.dateonboard DESC
	`
	branchID = strings.TrimSpace(branchID)
	// fmt.Printf("DEBUG - branchID (quoted): %q\n", branchID)
	// fmt.Printf("DEBUG - Executing query:\n%s\n", query)
	// fmt.Printf("DEBUG - Args: %v\n", branchID)

	rows, err := r.db.Query(query, branchID)
	if err != nil {
		//	fmt.Printf("DEBUG - Query error: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranchFull
	for rows.Next() {
		var e EmployeeWithBranchFull
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Role, &e.DateOnboard, &e.BaseSalary, &e.BranchID, &e.Status, &e.BranchName)
		if err != nil {
			//	fmt.Printf("DEBUG - Scan error: %v\n", err)
			return nil, err
		}
		employees = append(employees, e)
	}

	if err := rows.Err(); err != nil {
		//	fmt.Printf("DEBUG - Rows error: %v\n", err)
		return nil, err
	}

	//fmt.Printf("DEBUG - Found %d employees\n", len(employees))
	return employees, nil
}

// func (r *employeeRepository) GetByBranch(branchID string) ([]EmployeeWithBranchFull, error) {
// 	query := `
// 		SELECT e.employeeid, e.name, e.dob, e.gender, e.address,
// 		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
// 		       b.Branch_name as branch_name
// 		FROM employee e
// 		LEFT JOIN branch b ON e.branchid = b.branchid
// 		WHERE e.branchid = 'CN02' AND e.status = 'active'
// 		ORDER BY e.dateonboard DESC
// 	`
// 	fmt.Printf("DEBUG - branchID: %s\n", branchID)
// 	fmt.Printf("DEBUG - Query: %s\n", query)
// 	rows, err := r.db.Query(query)
// 	//rows, err := r.db.Query(query, branchID)
// 	if err != nil {
// 		fmt.Printf("DEBUG - Query error: %v\n", err)
// 		return nil, err
// 	}
// 	defer rows.Close()
// 	fmt.Printf("DEBUG - Rows: %v\n", rows)
// 	var employees []EmployeeWithBranchFull
// 	for rows.Next() {
// 		var e EmployeeWithBranchFull
// 		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
// 			&e.Role, &e.DateOnboard, &e.BaseSalary, &e.BranchID, &e.Status, &e.BranchName)
// 		if err != nil {
// 			fmt.Printf("DEBUG - Scan error: %v\n", err)
// 			return nil, err
// 		}
// 		employees = append(employees, e)
// 	}
// 	fmt.Printf("DEBUG - Found %d employees\n", len(employees))
// 	return employees, nil
// }

// SearchEmployees - Tìm kiếm nhân viên theo tên, chi nhánh, vị trí
func (r *employeeRepository) SearchEmployees(searchQuery, branchID, position string) ([]EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status, b.Branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.status = 'active'
	`
	args := []interface{}{}
	argIndex := 1

	if searchQuery != "" {
		query += fmt.Sprintf(" AND (e.name ILIKE $%d OR e.employeeid ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+searchQuery+"%")
		argIndex++
	}

	if branchID != "" {
		query += fmt.Sprintf(" AND e.branchid = $%d", argIndex)
		args = append(args, branchID)
		argIndex++
	}

	if position != "" {
		query += fmt.Sprintf(" AND e.role = $%d", argIndex)
		args = append(args, position)
		argIndex++
	}

	query += " ORDER BY e.name"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranch
	for rows.Next() {
		var e EmployeeWithBranch
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

// GetDistinctPositions - Lấy danh sách các vị trí khác nhau từ database
func (r *employeeRepository) GetDistinctPositions() ([]string, error) {
	query := `SELECT DISTINCT role FROM employee WHERE role IS NOT NULL AND role != '' AND status = 'active' ORDER BY role`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []string
	for rows.Next() {
		var position string
		if err := rows.Scan(&position); err != nil {
			return nil, err
		}
		positions = append(positions, position)
	}

	return positions, nil
}

// TestSearchEmployees - Hàm test để debug
func (r *employeeRepository) TestSearchEmployees(branchID string) ([]EmployeeWithBranch, error) {
	// Test query đơn giản
	query := `SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, b.Branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.branchid = $1`

	fmt.Printf("DEBUG - Test query: %s\n", query)
	fmt.Printf("DEBUG - BranchID parameter: '%s'\n", branchID)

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
		fmt.Printf("DEBUG - Found employee: %s (%s) in branch %s\n", e.Name, e.EmployeeID, e.BranchID)
	}

	fmt.Printf("DEBUG - Total employees found: %d\n", len(employees))
	return employees, nil
}

// IsManager - Kiểm tra nhân viên có phải quản lý không
func (r *employeeRepository) IsManager(employeeID string) (bool, string, error) {
	query := `
		SELECT b.branchid, b.Branch_name 
		FROM branch b 
		WHERE b.ManagerID = $1
	`

	var branchID, branchName string
	err := r.db.QueryRow(query, employeeID).Scan(&branchID, &branchName)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, "", nil // Không phải quản lý
		}
		return false, "", err
	}

	return true, branchName, nil // Là quản lý của chi nhánh
}

// GetEmployeesForManagerReplacement - Lấy danh sách nhân viên có thể thay thế làm quản lý
func (r *employeeRepository) GetEmployeesForManagerReplacement(branchID string, excludeEmployeeID string) ([]EmployeeWithBranch, error) {
	query := `
		SELECT e.employeeid, e.name, e.dob, e.gender, e.address, 
		       e.role, e.dateonboard, e.basesalary, e.branchid, e.status,
		       b.Branch_name as branch_name
		FROM employee e
		LEFT JOIN branch b ON e.branchid = b.branchid
		WHERE e.branchid = $1 
		  AND e.status = 'active' 
		  AND e.employeeid != $2
		ORDER BY e.name
	`

	rows, err := r.db.Query(query, branchID, excludeEmployeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []EmployeeWithBranch
	for rows.Next() {
		var e EmployeeWithBranch
		err := rows.Scan(&e.EmployeeID, &e.Name, &e.DateOfBirth, &e.Gender, &e.Address,
			&e.Position, &e.HireDate, &e.Salary, &e.BranchID, &e.Status, &e.BranchName)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

// UpdateBranchManager - Cập nhật quản lý chi nhánh
func (r *employeeRepository) UpdateBranchManager(branchID string, newManagerID string) error {
	_, err := r.db.Exec(`
		UPDATE branch 
		SET ManagerID = $2 
		WHERE branchid = $1
	`, branchID, newManagerID)
	return err
}
