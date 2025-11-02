// handlers/v1/customer_handler.go
package v1

import (
	"bank-system/models"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	//"strconv"
	"time"

	"github.com/gorilla/mux"
)

type CustomerHandler struct {
	customerRepo models.CustomerRepository
	branchRepo   models.BranchRepository
}

func NewCustomerHandler(customerRepo models.CustomerRepository, branchRepo models.BranchRepository) *CustomerHandler {
	return &CustomerHandler{
		customerRepo: customerRepo,
		branchRepo:   branchRepo,
	}
}

// ListCustomers - Hiển thị danh sách khách hàng
// ListCustomers - Hiển thị danh sách khách hàng
func (h *CustomerHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	customerType := r.URL.Query().Get("type")

	var customers []models.CustomerWithDetails
	var err error

	if query != "" || customerType != "" {
		customers, err = h.customerRepo.Search(query, customerType)
	} else {
		customers, err = h.customerRepo.GetAll()
	}

	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// fmt.Printf("Số lượng khách hàng: %d\n", len(customers))
	// for _, c := range customers {
	// 	fmt.Printf("KH: %s - %s - %s\n", c.CustomerID, c.Name, c.Email)
	// }

	data := map[string]interface{}{
		"Customers":    customers,
		"Query":        query,
		"CustomerType": customerType,
		"Title":        "Danh sách Khách hàng",
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/partials/search_bar.html",
		"templates/partials/action_buttons.html",
		"templates/customers/list.html",
	)
	if err != nil {
		http.Error(w, "Lỗi template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Sửa từ tmpl.Execute thành tmpl.ExecuteTemplate
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ShowCreateCustomerForm - Hiển thị form tạo khách hàng
func (h *CustomerHandler) ShowCreateCustomerForm(w http.ResponseWriter, r *http.Request) {
	// Lấy danh sách chi nhánh từ database
	branches, err := h.branchRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi lấy danh sách chi nhánh: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data := map[string]interface{}{
		"Title":    "Thêm Khách hàng mới",
		"Branches": branches,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/customers/create.html",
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

// CreateCustomer - Tạo khách hàng mới
func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	customerType := r.FormValue("type")
	if customerType == "" {
		http.Error(w, "Loại khách hàng không được để trống", http.StatusBadRequest)
		return
	}

	// Tạo ID khách hàng
	customerID := fmt.Sprintf("KH%03d", time.Now().Unix()%1000)

	customer := &models.CustomerWithDetails{
		Customer: models.Customer{
			CustomerID: customerID,
			Name:       r.FormValue("name"),
			Type:       customerType,
			Email:      r.FormValue("email"),
			Address:    r.FormValue("address"),
			BranchID:   r.FormValue("branch_id"),
		},
	}

	// Thêm thông tin chi tiết theo loại khách hàng
	if customerType == "individual" {
		customer.Individual = &models.IndividualCustomer{
			CustomerID:  customerID,
			IDNumber:    r.FormValue("id_number"),
			DateOfBirth: parseDate(r.FormValue("date_of_birth")),
			Job:         r.FormValue("job"),
		}
	} else if customerType == "organization" {
		customer.Organization = &models.OrganizationCustomer{
			CustomerID:      customerID,
			TaxNumber:       r.FormValue("tax_number"),
			Industry:        r.FormValue("industry"),
			DateEstablished: parseDate(r.FormValue("date_established")),
		}
	}

	if err := h.customerRepo.Create(customer); err != nil {
		http.Error(w, "Lỗi tạo khách hàng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/customers", http.StatusSeeOther)
}

// ShowEditCustomerForm - Hiển thị form sửa khách hàng
func (h *CustomerHandler) ShowEditCustomerForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["id"]

	customer, err := h.customerRepo.GetByID(customerID)
	if err != nil {
		http.Error(w, "Không tìm thấy khách hàng: "+err.Error(), http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Title":    "Sửa thông tin Khách hàng",
		"Customer": customer,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/customers/edit.html",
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

// UpdateCustomer - Cập nhật khách hàng
func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	customerID := vars["id"]

	customer, err := h.customerRepo.GetByID(customerID)
	if err != nil {
		http.Error(w, "Không tìm thấy khách hàng: "+err.Error(), http.StatusNotFound)
		return
	}

	// Cập nhật thông tin cơ bản
	customer.Name = r.FormValue("name")
	customer.Email = r.FormValue("email")
	customer.Address = r.FormValue("address")
	customer.BranchID = r.FormValue("branch_id")

	// Cập nhật thông tin chi tiết
	if customer.Type == "individual" && customer.Individual != nil {
		customer.Individual.IDNumber = r.FormValue("id_number")
		customer.Individual.DateOfBirth = parseDate(r.FormValue("date_of_birth"))
		customer.Individual.Job = r.FormValue("job")
	} else if customer.Type == "organization" && customer.Organization != nil {
		customer.Organization.TaxNumber = r.FormValue("tax_number")
		customer.Organization.Industry = r.FormValue("industry")
		customer.Organization.DateEstablished = parseDate(r.FormValue("date_established"))
	}

	if err := h.customerRepo.Update(customer); err != nil {
		http.Error(w, "Lỗi cập nhật khách hàng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/customers", http.StatusSeeOther)
}

// DeleteCustomer - Xóa khách hàng
func (h *CustomerHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["id"]

	if err := h.customerRepo.Delete(customerID); err != nil {
		http.Error(w, "Lỗi xóa khách hàng: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/customers", http.StatusSeeOther)
}

// GetCustomerDetails - API lấy chi tiết khách hàng (JSON)
func (h *CustomerHandler) GetCustomerDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["id"]

	customer, err := h.customerRepo.GetByID(customerID)
	if err != nil {
		http.Error(w, "Không tìm thấy khách hàng: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}

// Helper function để parse date
func parseDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return time.Time{}
	}
	return date
}
