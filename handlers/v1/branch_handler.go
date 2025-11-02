// handlers/v1/branch_handler.go
package v1

import (
	"bank-system/models"
	"encoding/json"
	"fmt"
	"html/template"

	//"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type BranchHandler struct {
	branchRepo   models.BranchRepository
	employeeRepo models.EmployeeRepository
	customerRepo models.CustomerRepository
}

func NewBranchHandler(branchRepo models.BranchRepository, employeeRepo models.EmployeeRepository, customerRepo models.CustomerRepository) *BranchHandler {
	return &BranchHandler{
		branchRepo:   branchRepo,
		employeeRepo: employeeRepo,
		customerRepo: customerRepo,
	}
}

// ListBranches - Hiển thị danh sách chi nhánh
func (h *BranchHandler) ListBranches(w http.ResponseWriter, r *http.Request) {
	searchQuery := strings.TrimSpace(r.URL.Query().Get("search"))

	var branches []models.BranchWithManager
	var err error
	var totalResults int
	fmt.Printf("searchQuery: %s\n", searchQuery)
	if searchQuery != "" {
		branches, err = h.branchRepo.SearchBranches(searchQuery)
		if err != nil {
			http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
			return
		}
		totalResults = len(branches)
	} else {
		branches, err = h.branchRepo.GetAll()
		if err != nil {
			http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
			return
		}
		totalResults = len(branches)
	}
	fmt.Printf("branches: %v\n", branches)
	data := map[string]interface{}{
		"Branches":     branches,
		"SearchQuery":  searchQuery,
		"TotalResults": totalResults,
		"Title":        "Danh sách Chi nhánh",
		"CurrentDate":  time.Now().Format("2/1/2006"),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/branches/list.html",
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

// ShowCreateBranchForm - Hiển thị form tạo chi nhánh
func (h *BranchHandler) ShowCreateBranchForm(w http.ResponseWriter, r *http.Request) {
	// Lấy danh sách nhân viên để chọn làm quản lý
	employees, err := h.employeeRepo.GetAvailableManagers()
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Employees":   employees,
		"Title":       "Thêm Chi nhánh mới",
		"CurrentDate": time.Now().Format("2/1/2006"),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/branches/create.html",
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

// CreateBranch - Tạo chi nhánh mới
func (h *BranchHandler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	branchName := strings.TrimSpace(r.FormValue("branch_name"))
	address := strings.TrimSpace(r.FormValue("address"))
	managerID := strings.TrimSpace(r.FormValue("manager_id"))

	// Validation
	if branchName == "" {
		http.Error(w, "Tên chi nhánh không được để trống", http.StatusBadRequest)
		return
	}

	if managerID == "" {
		http.Error(w, "Quản lý không được để trống", http.StatusBadRequest)
		return
	}

	// Tạo mã chi nhánh mới
	branchID, err := h.branchRepo.GenerateNextBranchID()
	if err != nil {
		http.Error(w, "Lỗi tạo mã chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// BƯỚC 1: Cập nhật role của nhân viên được chọn làm quản lý
	manager, err := h.employeeRepo.GetByID(managerID)
	if err != nil {
		http.Error(w, "Không tìm thấy nhân viên được chọn", http.StatusBadRequest)
		return
	}
	manager.Position = "Quản lý"
	if err := h.employeeRepo.Update(&manager.Employee); err != nil {
		http.Error(w, "Lỗi cập nhật quản lý: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// BƯỚC 2: Tạo chi nhánh mới
	branch := &models.Branch{
		BranchID:   branchID,
		BranchName: branchName,
		Address:    address,
		ManagerID:  managerID,
	}

	if err := h.branchRepo.Create(branch); err != nil {
		http.Error(w, "Lỗi tạo chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to branches list
	http.Redirect(w, r, "/branches", http.StatusSeeOther)
}

// ShowEditBranchForm - Hiển thị form chỉnh sửa chi nhánh
// lấy thông tin chi nhánh và danh sách nhân viên thuộc chi nhánh để chọn làm quản lý
// trả về form chỉnh sửa chi nhánh với danh sách nhân viên thuộc chi nhánh
// ví dụ: [{"employeeid": "1", "name": "Nguyễn Văn A", "position": "Quản lý"}, {"employeeid": "2", "name": "Nguyễn Văn B", "position": "Nhân viên giao dịch"}]

func (h *BranchHandler) ShowEditBranchForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	branchID := vars["id"]

	branch, err := h.branchRepo.GetByID(branchID)
	if err != nil {
		http.Error(w, "Không tìm thấy chi nhánh", http.StatusNotFound)
		return
	}

	// Chỉ lấy nhân viên thuộc chi nhánh này để chọn làm quản lý
	employees, err := h.employeeRepo.GetByBranch(branchID)
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}
	//log.Println("employees", employees)
	data := map[string]interface{}{
		"Branch":      branch,
		"Employees":   employees,
		"Title":       "Chỉnh sửa Chi nhánh",
		"CurrentDate": time.Now().Format("2/1/2006"),
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/branches/edit.html",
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

// UpdateBranch - Cập nhật chi nhánh
func (h *BranchHandler) UpdateBranch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	branchID := vars["id"]

	branchName := strings.TrimSpace(r.FormValue("branch_name"))
	address := strings.TrimSpace(r.FormValue("address"))
	managerID := strings.TrimSpace(r.FormValue("manager_id"))

	// Validation
	if branchName == "" {
		http.Error(w, "Tên chi nhánh không được để trống", http.StatusBadRequest)
		return
	}

	// Nếu managerID rỗng, set thành NULL
	if managerID == "" {
		http.Error(w, "Quản lý không được để trống", http.StatusBadRequest)
		return
	}

	// BƯỚC 1: Lấy thông tin chi nhánh hiện tại để so sánh
	currentBranch, err := h.branchRepo.GetByID(branchID)
	if err != nil {
		http.Error(w, "Không tìm thấy chi nhánh", http.StatusNotFound)
		return
	}

	// BƯỚC 2: Nếu thay đổi quản lý, cập nhật role của quản lý cũ và mới
	if currentBranch.ManagerID != managerID {
		// Cập nhật quản lý cũ thành nhân viên thường (nếu có)
		if currentBranch.ManagerID != "" {
			oldManager, err := h.employeeRepo.GetByID(currentBranch.ManagerID)
			if err == nil {
				oldManager.Position = "Nhân viên giao dịch"
				if err := h.employeeRepo.Update(&oldManager.Employee); err != nil {
					http.Error(w, "Lỗi cập nhật quản lý cũ: "+err.Error(), http.StatusInternalServerError)
					return
				}
			}
		}

		// Cập nhật quản lý mới thành quản lý
		newManager, err := h.employeeRepo.GetByID(managerID)
		if err != nil {
			http.Error(w, "Không tìm thấy nhân viên được chọn", http.StatusBadRequest)
			return
		}
		newManager.Position = "Quản lý"
		if err := h.employeeRepo.Update(&newManager.Employee); err != nil {
			http.Error(w, "Lỗi cập nhật quản lý mới: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// BƯỚC 3: Cập nhật thông tin chi nhánh
	branch := &models.Branch{
		BranchID:   branchID,
		BranchName: branchName,
		Address:    address,
		ManagerID:  managerID,
	}

	if err := h.branchRepo.Update(branch); err != nil {
		http.Error(w, "Lỗi cập nhật chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to branches list
	http.Redirect(w, r, "/branches", http.StatusSeeOther)
}

// DeleteBranch - Xóa chi nhánh với kiểm tra ràng buộc
func (h *BranchHandler) DeleteBranch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	branchID := strings.TrimSpace(vars["id"]) // Trim spaces để tránh lỗi

	// Kiểm tra có thể xóa chi nhánh không
	canDelete, employees, customers, err := h.branchRepo.CanDeleteBranch(branchID)
	if err != nil {
		http.Error(w, "Lỗi kiểm tra ràng buộc: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if !canDelete {
		// Lấy thông tin chi nhánh để hiển thị
		branch, err := h.branchRepo.GetByID(branchID)
		if err != nil {
			http.Error(w, "Không tìm thấy chi nhánh", http.StatusNotFound)
			return
		}

		// Lấy danh sách chi nhánh khác để chuyển nhân viên/khách hàng
		allBranches, err := h.branchRepo.GetAll()
		if err != nil {
			http.Error(w, "Lỗi lấy danh sách chi nhánh: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Loại bỏ chi nhánh hiện tại khỏi danh sách
		var otherBranches []models.BranchWithManager
		for _, b := range allBranches {
			if b.BranchID != branchID {
				otherBranches = append(otherBranches, b)
			}
		}

		// Hiển thị trang cảnh báo với form chuyển nhân viên/khách hàng
		data := map[string]interface{}{
			"Branch":        branch,
			"Employees":     employees,
			"Customers":     customers,
			"OtherBranches": otherBranches,
			"Title":         "Không thể xóa chi nhánh",
			"CurrentDate":   time.Now().Format("2/1/2006"),
		}

		tmpl, err := template.ParseFiles(
			"templates/layout.html",
			"templates/header.html",
			"templates/sidebar.html",
			"templates/branches/delete_warning.html",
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

	// Nếu có thể xóa, thực hiện xóa
	if err := h.branchRepo.Delete(branchID); err != nil {
		http.Error(w, "Lỗi xóa chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to branches list
	http.Redirect(w, r, "/branches", http.StatusSeeOther)
}

// TransferEmployees - Chuyển nhân viên và khách hàng sang chi nhánh khác
func (h *BranchHandler) TransferEmployees(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	branchID := strings.TrimSpace(vars["id"])
	newBranchID := strings.TrimSpace(r.FormValue("new_branch_id"))

	// Validation
	if newBranchID == "" {
		http.Error(w, "Vui lòng chọn chi nhánh đích", http.StatusBadRequest)
		return
	}

	// Kiểm tra chi nhánh đích có tồn tại không
	_, err := h.branchRepo.GetByID(newBranchID)
	if err != nil {
		http.Error(w, "Chi nhánh đích không tồn tại", http.StatusBadRequest)
		return
	}

	// BƯỚC 1: Xóa quyền quản lý của chi nhánh hiện tại
	if err := h.branchRepo.RemoveManagerFromBranch(branchID); err != nil {
		http.Error(w, "Lỗi xóa quyền quản lý: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// BƯỚC 2: Lấy danh sách nhân viên cần chuyển
	employees, err := h.branchRepo.GetEmployeesByBranch(branchID)
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách nhân viên: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// BƯỚC 3: Chuyển tất cả nhân viên sang chi nhánh mới
	for _, employee := range employees {
		employee.BranchID = newBranchID
		if err := h.employeeRepo.Update(&employee.Employee); err != nil {
			http.Error(w, "Lỗi chuyển nhân viên "+employee.Name+": "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// BƯỚC 4: Lấy danh sách khách hàng cần chuyển
	customers, err := h.branchRepo.GetCustomersByBranch(branchID)
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách khách hàng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// BƯỚC 5: Chuyển tất cả khách hàng sang chi nhánh mới
	for _, customer := range customers {
		// Tạo CustomerWithDetails từ CustomerWithBranch
		customerWithDetails := &models.CustomerWithDetails{
			Customer: customer.Customer,
		}
		customerWithDetails.BranchID = newBranchID

		if err := h.customerRepo.Update(customerWithDetails); err != nil {
			http.Error(w, "Lỗi chuyển khách hàng "+customer.Name+": "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// BƯỚC 6: Sau khi chuyển hết nhân viên và khách hàng, xóa chi nhánh
	if err := h.branchRepo.Delete(branchID); err != nil {
		http.Error(w, "Lỗi xóa chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to branches list
	http.Redirect(w, r, "/branches", http.StatusSeeOther)
}

// GetBranchDetails - Lấy thông tin chi tiết chi nhánh (API)
func (h *BranchHandler) GetBranchDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	branchID := vars["id"]

	branch, err := h.branchRepo.GetByID(branchID)
	if err != nil {
		http.Error(w, "Không tìm thấy chi nhánh", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(branch)
}
