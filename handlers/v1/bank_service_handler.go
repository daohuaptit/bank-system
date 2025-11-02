package v1

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"bank-system/models"
)

type BankServiceHandler struct {
	serviceRepo models.BankServiceRepository
}

func NewBankServiceHandler(serviceRepo models.BankServiceRepository) *BankServiceHandler {
	return &BankServiceHandler{
		serviceRepo: serviceRepo,
	}
}

// ShowServicesList displays the list of all bank services
func (h *BankServiceHandler) ShowServicesList(w http.ResponseWriter, r *http.Request) {
	services, err := h.serviceRepo.GetAll()
	if err != nil {
		http.Error(w, "Lỗi truy vấn dữ liệu dịch vụ: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":    "Danh sách Dịch vụ ngân hàng",
		"Services": services,
	}

	tmpl, err := template.New("layout").ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/bank-services/index.html",
	)
	if err != nil {
		http.Error(w, "Lỗi tải template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ShowCreateServiceForm displays the form to create a new service
func (h *BankServiceHandler) ShowCreateServiceForm(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Tạo Dịch vụ Mới",
	}

	tmpl, err := template.New("layout").ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/bank-services/create.html",
	)
	if err != nil {
		http.Error(w, "Lỗi tải template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// CreateService handles the creation of a new service
func (h *BankServiceHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Lỗi phân tích form: "+err.Error(), http.StatusBadRequest)
		return
	}

	serviceID := strings.TrimSpace(r.FormValue("serviceID"))
	name := strings.TrimSpace(r.FormValue("name"))
	description := strings.TrimSpace(r.FormValue("description"))
	feeStr := strings.TrimSpace(r.FormValue("fee"))

	// Validation
	if serviceID == "" {
		http.Error(w, "Mã dịch vụ không được để trống", http.StatusBadRequest)
		return
	}
	if name == "" {
		http.Error(w, "Tên dịch vụ không được để trống", http.StatusBadRequest)
		return
	}
	if len(serviceID) > 10 {
		http.Error(w, "Mã dịch vụ không được vượt quá 10 ký tự", http.StatusBadRequest)
		return
	}
	if len(name) > 100 {
		http.Error(w, "Tên dịch vụ không được vượt quá 100 ký tự", http.StatusBadRequest)
		return
	}

	// Check if service already exists
	exists, err := h.serviceRepo.CheckServiceExists(serviceID)
	if err != nil {
		http.Error(w, "Lỗi kiểm tra dịch vụ: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, "Mã dịch vụ đã tồn tại", http.StatusBadRequest)
		return
	}

	// Parse fee
	var fee *float64
	if feeStr != "" {
		feeValue, err := strconv.ParseFloat(feeStr, 64)
		if err != nil {
			http.Error(w, "Phí dịch vụ không hợp lệ", http.StatusBadRequest)
			return
		}
		if feeValue < 0 {
			http.Error(w, "Phí dịch vụ không được âm", http.StatusBadRequest)
			return
		}
		fee = &feeValue
	}

	// Create service
	service := &models.BankService{
		ServiceID:   serviceID,
		Name:        name,
		Description: models.NullStringFrom(description),
		Fee:         models.NullFloat64FromPtr(fee),
	}

	err = h.serviceRepo.Create(service)
	if err != nil {
		http.Error(w, "Lỗi tạo dịch vụ: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to services list
	http.Redirect(w, r, "/bank-services", http.StatusSeeOther)
}

// ShowServiceDetail displays the detail of a service
func (h *BankServiceHandler) ShowServiceDetail(w http.ResponseWriter, r *http.Request) {
	// Extract service ID from URL path
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	serviceID := pathParts[2]

	service, err := h.serviceRepo.GetByID(serviceID)
	if err != nil {
		http.Error(w, "Không tìm thấy dịch vụ: "+err.Error(), http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Title":   "Chi tiết Dịch vụ",
		"Service": service,
	}

	tmpl, err := template.New("layout").ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/bank-services/detail.html",
	)
	if err != nil {
		http.Error(w, "Lỗi tải template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ShowEditServiceForm displays the form to edit a service
func (h *BankServiceHandler) ShowEditServiceForm(w http.ResponseWriter, r *http.Request) {
	// Extract service ID from URL path
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	serviceID := pathParts[2]

	service, err := h.serviceRepo.GetByID(serviceID)
	if err != nil {
		http.Error(w, "Không tìm thấy dịch vụ: "+err.Error(), http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Title":   "Chỉnh sửa Dịch vụ",
		"Service": service,
	}

	tmpl, err := template.New("layout").ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/bank-services/edit.html",
	)
	if err != nil {
		http.Error(w, "Lỗi tải template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Lỗi render template: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// UpdateService handles the update of a service
func (h *BankServiceHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract service ID from URL path
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	serviceID := pathParts[2]

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Lỗi phân tích form: "+err.Error(), http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	description := strings.TrimSpace(r.FormValue("description"))
	feeStr := strings.TrimSpace(r.FormValue("fee"))

	// Validation
	if name == "" {
		http.Error(w, "Tên dịch vụ không được để trống", http.StatusBadRequest)
		return
	}
	if len(name) > 100 {
		http.Error(w, "Tên dịch vụ không được vượt quá 100 ký tự", http.StatusBadRequest)
		return
	}

	// Parse fee
	var fee *float64
	if feeStr != "" {
		feeValue, err := strconv.ParseFloat(feeStr, 64)
		if err != nil {
			http.Error(w, "Phí dịch vụ không hợp lệ", http.StatusBadRequest)
			return
		}
		if feeValue < 0 {
			http.Error(w, "Phí dịch vụ không được âm", http.StatusBadRequest)
			return
		}
		fee = &feeValue
	}

	// Update service
	service := &models.BankService{
		ServiceID:   serviceID,
		Name:        name,
		Description: models.NullStringFrom(description),
		Fee:         models.NullFloat64FromPtr(fee),
	}

	err = h.serviceRepo.Update(service)
	if err != nil {
		http.Error(w, "Lỗi cập nhật dịch vụ: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to services list
	http.Redirect(w, r, "/bank-services", http.StatusSeeOther)
}

// DeleteService handles the deletion of a service
func (h *BankServiceHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract service ID from URL path
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	serviceID := pathParts[2]

	err := h.serviceRepo.Delete(serviceID)
	if err != nil {
		http.Error(w, "Lỗi xóa dịch vụ: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to services list
	http.Redirect(w, r, "/bank-services", http.StatusSeeOther)
}
