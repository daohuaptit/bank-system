// main.go
package main

import (
	v1 "bank-system/handlers/v1"
	"bank-system/models"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Không tìm thấy file .env, sử dụng cấu hình mặc định")
	}

	// Initialize database
	models.InitDB()
	defer models.CloseDB()

	// Initialize repositories
	customerRepo := models.NewCustomerRepository(models.DB)
	branchRepo := models.NewBranchRepository(models.DB)
	employeeRepo := models.NewEmployeeRepository(models.DB)
	accountRepo := models.NewAccountRepository(models.DB)
	transactionRepo := models.NewTransactionRepository(models.DB)
	commissionRepo := models.NewCommissionRepository(models.DB)
	bankServiceRepo := models.NewBankServiceRepository(models.DB)

	// Initialize handlers
	customerHandler := v1.NewCustomerHandler(customerRepo, branchRepo)
	branchHandler := v1.NewBranchHandler(branchRepo, employeeRepo, customerRepo)
	employeeHandler := v1.NewEmployeeHandler(employeeRepo, branchRepo)
	accountHandler := v1.NewAccountHandler(accountRepo)
	transactionHandler := v1.NewTransactionHandler(transactionRepo, accountRepo)
	salaryHandler := v1.NewSalaryHandler(commissionRepo, employeeRepo)
	dashboardHandler := v1.NewDashboardHandler(accountRepo, transactionRepo, customerRepo, employeeRepo)
	reportHandler := v1.NewReportHandler(accountRepo, transactionRepo, customerRepo)
	bankServiceHandler := v1.NewBankServiceHandler(bankServiceRepo)

	// Initialize router
	router := mux.NewRouter()

	// Static files
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Dashboard
	router.HandleFunc("/", dashboardHandler.ShowDashboard).Methods("GET")

	// Reports
	router.HandleFunc("/reports", reportHandler.ShowReports).Methods("GET")
	router.HandleFunc("/reports/top-customers", reportHandler.ShowTopCustomers).Methods("GET")
	router.HandleFunc("/reports/credit-accounts", reportHandler.ShowCreditAccounts).Methods("GET")
	router.HandleFunc("/reports/interest-payments", reportHandler.ShowInterestPayments).Methods("GET")

	// Customer routes
	router.HandleFunc("/customers", customerHandler.ListCustomers).Methods("GET")
	router.HandleFunc("/customers/new", customerHandler.ShowCreateCustomerForm).Methods("GET")
	router.HandleFunc("/customers/create", customerHandler.CreateCustomer).Methods("POST")
	router.HandleFunc("/customers/{id}/edit", customerHandler.ShowEditCustomerForm).Methods("GET")
	router.HandleFunc("/customers/{id}/update", customerHandler.UpdateCustomer).Methods("POST")
	router.HandleFunc("/customers/{id}/delete", customerHandler.DeleteCustomer).Methods("POST")
	router.HandleFunc("/api/customers/{id}", customerHandler.GetCustomerDetails).Methods("GET")

	// Branch routes
	router.HandleFunc("/branches", branchHandler.ListBranches).Methods("GET")
	router.HandleFunc("/branches/new", branchHandler.ShowCreateBranchForm).Methods("GET")
	router.HandleFunc("/branches/create", branchHandler.CreateBranch).Methods("POST")
	router.HandleFunc("/branches/{id}/edit", branchHandler.ShowEditBranchForm).Methods("GET")
	router.HandleFunc("/branches/{id}/update", branchHandler.UpdateBranch).Methods("POST")
	router.HandleFunc("/branches/{id}/delete", branchHandler.DeleteBranch).Methods("POST")
	router.HandleFunc("/branches/{id}/transfer", branchHandler.TransferEmployees).Methods("POST") // Thêm route mới
	router.HandleFunc("/api/branches/{id}", branchHandler.GetBranchDetails).Methods("GET")

	// Employee routes
	router.HandleFunc("/employees", employeeHandler.ListEmployees).Methods("GET")
	router.HandleFunc("/employees/new", employeeHandler.ShowCreateEmployeeForm).Methods("GET")
	router.HandleFunc("/employees/create", employeeHandler.CreateEmployee).Methods("POST")
	router.HandleFunc("/employees/{id}/edit", employeeHandler.ShowEditEmployeeForm).Methods("GET")
	router.HandleFunc("/employees/{id}/update", employeeHandler.UpdateEmployee).Methods("POST")
	router.HandleFunc("/employees/{id}/delete", employeeHandler.DeleteEmployee).Methods("POST")
	router.HandleFunc("/api/employees/{id}", employeeHandler.GetEmployeeDetails).Methods("GET")
	router.HandleFunc("/api/employees", employeeHandler.GetAllEmployees).Methods("GET")
	router.HandleFunc("/employees/{id}/replace-manager", employeeHandler.ReplaceManagerAndDelete).Methods("POST") // Thêm route mới
	// Salary routes
	router.HandleFunc("/employees/salary", salaryHandler.ShowSalaryPage).Methods("GET")
	router.HandleFunc("/employees/{id}/salary", salaryHandler.ShowEmployeeSalary).Methods("GET")

	// Account routes
	router.HandleFunc("/accounts", accountHandler.ListAccounts).Methods("GET")
	router.HandleFunc("/accounts/new", accountHandler.ShowCreateAccountForm).Methods("GET")
	router.HandleFunc("/accounts/create", accountHandler.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{id}/edit", accountHandler.ShowEditAccountForm).Methods("GET")
	router.HandleFunc("/accounts/{id}/update", accountHandler.UpdateAccount).Methods("POST")
	router.HandleFunc("/accounts/{id}/delete", accountHandler.DeleteAccount).Methods("POST")
	router.HandleFunc("/api/accounts/{id}", accountHandler.GetAccountDetails).Methods("GET")
	router.HandleFunc("/api/accounts", accountHandler.GetAllAccounts).Methods("GET")

	// Transaction routes
	router.HandleFunc("/transactions", transactionHandler.ListTransactions).Methods("GET")
	router.HandleFunc("/transactions/new", transactionHandler.ShowCreateTransactionForm).Methods("GET")
	router.HandleFunc("/transactions/create", transactionHandler.CreateTransaction).Methods("POST")
	router.HandleFunc("/api/transactions/{id}", transactionHandler.GetTransactionDetails).Methods("GET")

	// Bank Service routes
	router.HandleFunc("/bank-services", bankServiceHandler.ShowServicesList).Methods("GET")
	router.HandleFunc("/bank-services/create", bankServiceHandler.ShowCreateServiceForm).Methods("GET")
	router.HandleFunc("/bank-services", bankServiceHandler.CreateService).Methods("POST")
	router.HandleFunc("/bank-services/{id}", bankServiceHandler.ShowServiceDetail).Methods("GET")
	router.HandleFunc("/bank-services/{id}/edit", bankServiceHandler.ShowEditServiceForm).Methods("GET")
	router.HandleFunc("/bank-services/{id}/update", bankServiceHandler.UpdateService).Methods("POST")
	router.HandleFunc("/bank-services/{id}/delete", bankServiceHandler.DeleteService).Methods("POST")

	// Report routes
	router.HandleFunc("/reports", dashboardHandler.ShowDashboard).Methods("GET")
	router.HandleFunc("/reports/employee-salary", salaryHandler.ShowSalaryPage).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("✅ Kết nối database thành công!")
	log.Printf("🚀 Server đang chạy tại http://localhost:%s", port)
	log.Printf("📊 Dashboard: http://localhost:%s/", port)
	log.Printf("👥 Customers: http://localhost:%s/customers", port)
	log.Printf("📈 Reports: http://localhost:%s/reports/employee-salary", port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("Lỗi khởi động server:", err)
	}
}
