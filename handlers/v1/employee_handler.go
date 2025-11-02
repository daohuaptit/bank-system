package v1

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings" // Thêm import strings
	"time"

	"bank-system/models"

	"github.com/gorilla/mux"
)

type EmployeeHandler struct {
	employeeRepo models.EmployeeRepository
	branchRepo   models.BranchRepository // Thêm branchRepo
}

func NewEmployeeHandler(employeeRepo models.EmployeeRepository, branchRepo models.BranchRepository) *EmployeeHandler {
	return &EmployeeHandler{
		employeeRepo: employeeRepo,
		branchRepo:   branchRepo, // Thêm branchRepo
	}
}

// ListEmployees - Hiển thị danh sách nhân viên
func (h *EmployeeHandler) ListEmployees(w http.ResponseWriter, r *http.Request) {
	searchQuery := strings.TrimSpace(r.URL.Query().Get("search"))
	branchID := strings.TrimSpace(r.URL.Query().Get("branch_id"))
	position := strings.TrimSpace(r.URL.Query().Get("position"))

	// Debug logging
	fmt.Printf("DEBUG - Search params: searchQuery='%s', branchID='%s', position='%s'\n", searchQuery, branchID, position)

	var employees []models.EmployeeWithBranch
	var err error

	if searchQuery != "" || branchID != "" || position != "" {
		fmt.Printf("DEBUG - Calling SearchEmployees with: searchQuery='%s', branchID='%s', position='%s'\n", searchQuery, branchID, position)
		employees, err = h.employeeRepo.SearchEmployees(searchQuery, branchID, position)
		fmt.Printf("DEBUG - SearchEmployees returned %d employees\n", len(employees))
	} else {
		fmt.Printf("DEBUG - Calling GetAll\n")
		employees, err = h.employeeRepo.GetAll()
		fmt.Printf("DEBUG - GetAll returned %d employees\n", len(employees))
	}

	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy danh sách chi nhánh để hiển thị trong dropdown
	branches, err := h.branchRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy danh sách vị trí để hiển thị trong dropdown
	positions, err := h.employeeRepo.GetDistinctPositions()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách vị trí: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Employees":    employees,
		"Branches":     branches,  // Danh sách chi nhánh từ DB
		"Positions":    positions, // Danh sách vị trí từ DB
		"SearchQuery":  searchQuery,
		"BranchID":     branchID,
		"Position":     position,
		"Title":        "Danh sách Nhân viên",
		"CurrentDate":  time.Now().Format("2/1/2006"),
		"TotalResults": len(employees),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/employees/list.html",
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

// ShowCreateEmployeeForm - Hiển thị form tạo nhân viên
func (h *EmployeeHandler) ShowCreateEmployeeForm(w http.ResponseWriter, r *http.Request) {
	// Lấy danh sách chi nhánh để hiển thị trong dropdown
	branches, err := h.branchRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy danh sách vị trí để hiển thị trong dropdown
	positions, err := h.employeeRepo.GetDistinctPositions()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách vị trí: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":     "Thêm Nhân viên mới",
		"Branches":  branches,  // Thêm danh sách chi nhánh
		"Positions": positions, // Thêm danh sách vị trí
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/employees/create.html",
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

// CreateEmployee - Tạo nhân viên mới
func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	// Parse salary
	salary, err := strconv.ParseFloat(r.FormValue("salary"), 64)
	if err != nil {
		http.Error(w, "Lương không hợp lệ", http.StatusBadRequest)
		return
	}

	// Tạo ID nhân viên
	employeeID := fmt.Sprintf("NV%03d", time.Now().Unix()%1000)

	employee := &models.Employee{
		EmployeeID:  employeeID,
		Name:        r.FormValue("name"),
		DateOfBirth: parseDate(r.FormValue("date_of_birth")),
		Gender:      r.FormValue("gender"),
		Address:     r.FormValue("address"),
		Position:    r.FormValue("position"),
		HireDate:    time.Now(),
		Salary:      salary,
		BranchID:    r.FormValue("branch_id"),
		Status:      "active", // Set status mặc định
	}

	if err := h.employeeRepo.Create(employee); err != nil {
		http.Error(w, "Lỗi tạo nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/employees", http.StatusSeeOther)
}

// ShowEditEmployeeForm - Hiển thị form sửa nhân viên
func (h *EmployeeHandler) ShowEditEmployeeForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["id"]

	employee, err := h.employeeRepo.GetByID(employeeID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
		return
	}

	// Lấy danh sách chi nhánh để hiển thị trong dropdown
	branches, err := h.branchRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Lấy danh sách vị trí để hiển thị trong dropdown
	positions, err := h.employeeRepo.GetDistinctPositions()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách vị trí: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":     "Sửa thông tin Nhân viên",
		"Employee":  employee,
		"Branches":  branches,  // Thêm danh sách chi nhánh
		"Positions": positions, // Thêm danh sách vị trí
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/employees/edit.html",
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

// UpdateEmployee - Cập nhật nhân viên
func (h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	employeeID := vars["id"]

	employee, err := h.employeeRepo.GetByID(employeeID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
		return
	}

	// Parse salary
	salary, err := strconv.ParseFloat(r.FormValue("salary"), 64)
	if err != nil {
		http.Error(w, "Lương không hợp lệ", http.StatusBadRequest)
		return
	}

	// Cập nhật thông tin
	employee.Name = r.FormValue("name")
	employee.DateOfBirth = parseDate(r.FormValue("date_of_birth"))
	employee.Gender = r.FormValue("gender")
	employee.Address = r.FormValue("address")
	employee.Position = r.FormValue("position")
	employee.Salary = salary
	employee.BranchID = r.FormValue("branch_id")

	if err := h.employeeRepo.Update(&employee.Employee); err != nil {
		http.Error(w, "Lỗi cập nhật nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/employees", http.StatusSeeOther)
}

// DeleteEmployee - Xóa nhân viên với kiểm tra quản lý
func (h *EmployeeHandler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	employeeID := vars["id"]

	// Kiểm tra nhân viên có phải quản lý không
	isManager, branchName, err := h.employeeRepo.IsManager(employeeID)
	if err != nil {
		http.Error(w, "Lỗi kiểm tra quản lý: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if isManager {
		// Lấy thông tin nhân viên để hiển thị
		employee, err := h.employeeRepo.GetByID(employeeID)
		if err != nil {
			http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
			return
		}

		// Lấy danh sách nhân viên có thể thay thế làm quản lý
		replacementEmployees, err := h.employeeRepo.GetEmployeesForManagerReplacement(employee.BranchID, employeeID)
		if err != nil {
			http.Error(w, "Lỗi lấy danh sách nhân viên thay thế: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Nếu không có nhân viên nào để thay thế
		if len(replacementEmployees) == 0 {
			http.Error(w, "Không thể xóa quản lý vì không có nhân viên nào khác trong chi nhánh để thay thế", http.StatusBadRequest)
			return
		}

		// Hiển thị trang yêu cầu chọn quản lý mới
		data := map[string]interface{}{
			"Employee":             employee,
			"BranchName":           branchName,
			"ReplacementEmployees": replacementEmployees,
			"Title":                "Chọn quản lý mới",
		}

		tmpl, err := template.ParseFiles(
			"templates/layout.html",
			"templates/header.html",
			"templates/sidebar.html",
			"templates/employees/select_new_manager.html",
		)
		if err != nil {
			http.Error(w, "Lỗi template: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
			return
		}
		return
	}

	// Nếu không phải quản lý, xóa mềm trực tiếp
	if err := h.employeeRepo.Delete(employeeID); err != nil {
		http.Error(w, "Lỗi xóa nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/employees", http.StatusSeeOther)
}

// ReplaceManagerAndDelete - Thay thế quản lý và xóa nhân viên cũ
func (h *EmployeeHandler) ReplaceManagerAndDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	oldManagerID := vars["id"]
	newManagerID := strings.TrimSpace(r.FormValue("new_manager_id"))

	// Validation
	if newManagerID == "" {
		http.Error(w, "Vui lòng chọn quản lý mới", http.StatusBadRequest)
		return
	}

	// Lấy thông tin nhân viên cũ
	oldEmployee, err := h.employeeRepo.GetByID(oldManagerID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
		return
	}

	// Cập nhật quản lý mới cho chi nhánh
	if err := h.employeeRepo.UpdateBranchManager(oldEmployee.BranchID, newManagerID); err != nil {
		http.Error(w, "Lỗi cập nhật quản lý mới: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Xóa mềm nhân viên cũ
	if err := h.employeeRepo.Delete(oldManagerID); err != nil {
		http.Error(w, "Lỗi xóa nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/employees", http.StatusSeeOther)
}

// GetEmployeeDetails - Lấy thông tin chi tiết nhân viên (API)
func (h *EmployeeHandler) GetEmployeeDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["id"]

	employee, err := h.employeeRepo.GetByID(employeeID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Simple JSON response
	jsonResponse := fmt.Sprintf(`{
		"employee_id": "%s",
		"name": "%s",
		"branch_name": "%s",
		"position": "%s",
		"salary": %.0f
	}`, employee.EmployeeID, employee.Name, employee.BranchName, employee.Position, employee.Salary)

	w.Write([]byte(jsonResponse))
}

// GetAllEmployees - API endpoint để lấy tất cả nhân viên (JSON)
func (h *EmployeeHandler) GetAllEmployees(w http.ResponseWriter, r *http.Request) {
	employees, err := h.employeeRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi truy vấn nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Convert to JSON response
	type EmployeeResponse struct {
		EmployeeID string `json:"EmployeeID"`
		Name       string `json:"Name"`
		Role       string `json:"Role"`
		BranchName string `json:"BranchName"`
	}

	var response []EmployeeResponse
	for _, employee := range employees {
		response = append(response, EmployeeResponse{
			EmployeeID: employee.EmployeeID,
			Name:       employee.Name,
			Role:       employee.Position,
			BranchName: employee.BranchName,
		})
	}

	json.NewEncoder(w).Encode(response)
}
