# 🏦 Hệ thống Quản lý Ngân hàng

Hệ thống quản lý hoạt động ngân hàng được xây dựng bằng Go với PostgreSQL, đáp ứng đầy đủ các yêu cầu quản lý khách hàng, tài khoản, giao dịch và báo cáo.

## ✨ Tính năng chính

### 📌 1. Quản lý danh mục (CRUD cơ bản)
- ✅ **Quản lý Chi nhánh** - Hiển thị danh sách, thêm/sửa/xóa, chọn quản lý chi nhánh
- ✅ **Quản lý Nhân viên** - Nhập thông tin, phân về chi nhánh, chỉ định vai trò quản lý
- ✅ **Quản lý Khách hàng** - Phân biệt cá nhân/doanh nghiệp với thông tin phù hợp
- ✅ **Quản lý Loại tài khoản** - Định nghĩa tín dụng, gửi tiền, vay vốn kèm mô tả
- ✅ **Quản lý Lãi suất** - Thiết lập lãi suất theo loại tài khoản, thời hạn, đối tượng

### 📌 2. Quản lý Tài khoản Ngân hàng
- ✅ **Mở tài khoản** - Chọn khách hàng → loại tài khoản → kiểm tra giới hạn mở
- ✅ **Hiển thị danh sách** - Theo khách hàng, theo chi nhánh, theo loại
- ✅ **Đóng tài khoản** - Xác nhận, lưu lịch sử, kiểm tra điều kiện
- ✅ **Xem chi tiết tài khoản** - Số dư, hạn mức, lãi suất, ngày mở, trạng thái
- ✅ **Kiểm tra mã tài khoản** - Mã có chứa mã chi nhánh (VD: CN01-CC-00012)

### 📌 3. Giao dịch Ngân hàng
- ✅ **Giao dịch mở/tắt tài khoản** - Ghi nhận nhân viên xử lý, thời gian, lý do
- ✅ **Thanh toán nợ tín dụng** - Nộp tiền mặt hoặc trừ từ tài khoản gửi tiền
- ✅ **Kiểm tra số dư tối thiểu** - Kiểm tra sau khi trừ, số dư ≥ mức tối thiểu
- ✅ **Giao dịch vay tiền** - Cho DN: số tiền vay, kỳ hạn, lãi suất
- ✅ **Trả nợ khoản vay** - Trả gốc/lãi, cập nhật dư nợ
- ✅ **Gửi/rút tiền** - Áp dụng lãi suất, kiểm tra số dư tối thiểu
- ✅ **Lịch sử giao dịch** - Theo tài khoản, khách hàng, nhân viên, thời gian

### 📌 4. Báo cáo & Truy vấn
- ✅ **Báo cáo lương nhân viên** - Tên NV, chi nhánh, số tài khoản mở, tiền thưởng, tổng lương
- ✅ **Danh sách KH + tổng tiền giao dịch** - Lọc theo loại tài khoản, theo tháng
- ✅ **Danh sách tài khoản tín dụng + dư nợ** - Sắp xếp giảm dần theo số nợ
- ✅ **Top 10 khách hàng gửi tiền** - Tổng tiền gửi trên tất cả tài khoản
- ✅ **Thông tin khoản vay & tiền gửi của DN** - Tên DN, số tài khoản, số dư, lãi suất
- ✅ **Tổng lãi ngân hàng thu được** - Từ tài khoản vay và tín dụng
- ✅ **Tổng lãi ngân hàng phải trả** - Cho tài khoản gửi của KH cá nhân và DN
- ✅ **Lọc theo thời gian** - Tất cả báo cáo có chọn khoảng thời gian

### 📌 5. Xử lý ràng buộc & cảnh báo
- ✅ **Cảnh báo vượt hạn mức tín dụng** - Không cho giao dịch nếu tổng nợ > hạn mức
- ✅ **Cảnh báo vượt giới hạn mở tài khoản** - KH cá nhân không thể mở tài khoản tín dụng thứ 3
- ✅ **Cảnh báo rút tiền dưới mức tối thiểu** - Không cho rút nếu số dư sau rút < mức tối thiểu
- ✅ **Thông báo lỗi ngay trên form** - Popup/modal/toast thông báo nguyên nhân lỗi
- ✅ **Gợi ý thay thế** - "Không thể mở tài khoản tín dụng, bạn đã đạt giới hạn 2 tài khoản"

## 🚀 Cài đặt và Chạy

### Yêu cầu hệ thống
- Go 1.23+
- PostgreSQL 14+
- Git

### 1. Clone repository
```bash
git clone <repository-url>
cd bank-system
```

### 2. Cài đặt dependencies
```bash
go mod tidy
```

### 3. Cấu hình database
```bash
# Tạo database
createdb banksystem

# Chạy script tạo bảng
psql -U admin -d banksystem -f init_fixed.sql

# Chèn dữ liệu mẫu (3 tháng giao dịch)
psql -U admin -d banksystem -f data.sql
```

### 4. Cấu hình environment
```bash
# File .env đã được tạo sẵn
# Có thể chỉnh sửa nếu cần
cat .env
```

### 5. Chạy server
```bash
# Build và chạy
go build -o bank-system
./bank-system

# Hoặc chạy trực tiếp
go run main.go
```

### 6. Truy cập ứng dụng
- 🌐 **Dashboard**: http://localhost:8080
- 👥 **Khách hàng**: http://localhost:8080/customers
- 🏢 **Chi nhánh**: http://localhost:8080/branches
- 👨‍💼 **Nhân viên**: http://localhost:8080/employees
- 💳 **Tài khoản**: http://localhost:8080/accounts
- 💰 **Giao dịch**: http://localhost:8080/transactions
- 📊 **Báo cáo**: http://localhost:8080/reports/employee-salary

## 🏗️ Kiến trúc hệ thống

### Cấu trúc thư mục
```
bank-system/
├── main.go                 # Entry point
├── go.mod                  # Go modules
├── .env                    # Environment variables
├── models/                 # Data models & repositories
│   ├── db.go              # Database connection
│   ├── customer.go        # Customer models & repository
│   ├── branch.go          # Branch models & repository
│   ├── employee.go        # Employee models & repository
│   ├── account.go         # Account models & repository
│   └── transaction.go     # Transaction models & repository
├── handlers/v1/           # HTTP handlers
│   ├── common.go          # Common utilities
│   ├── customer_handler.go
│   ├── branch_handler.go
│   ├── employee_handler.go
│   ├── account_handler.go
│   ├── transaction_handler.go
│   └── report_handler.go
├── templates/             # HTML templates
│   ├── layout.html        # Base layout
│   ├── header.html        # Header
│   ├── sidebar.html       # Navigation
│   ├── customers/         # Customer templates
│   ├── branches/          # Branch templates
│   ├── employees/         # Employee templates
│   ├── accounts/          # Account templates
│   ├── transactions/      # Transaction templates
│   ├── reports/           # Report templates
│   └── partials/          # Partial templates
├── static/css/            # CSS styles
│   └── style.css
├── init_fixed.sql         # Database schema
├── data.sql              # Sample data
└── drop_all.sql          # Cleanup script
```

### Design Patterns
- **Repository Pattern** - Tách biệt logic truy cập dữ liệu
- **Clean Architecture** - Phân tách rõ ràng các layer
- **Interface-driven Development** - Sử dụng interface cho flexibility
- **Dependency Injection** - Inject dependencies thông qua constructor

### Database Schema
- **Customer** - Thông tin khách hàng (cá nhân/doanh nghiệp)
- **Branch** - Chi nhánh ngân hàng
- **Employee** - Nhân viên ngân hàng
- **AccountType** - Loại tài khoản (credit, debit, saving, loan)
- **BankAccount** - Tài khoản ngân hàng
- **Transaction** - Giao dịch ngân hàng
- **Views & Functions** - Báo cáo và xử lý nghiệp vụ

## 🔧 API Endpoints

### Customer Management
- `GET /customers` - Danh sách khách hàng
- `GET /customers/new` - Form tạo khách hàng
- `POST /customers/create` - Tạo khách hàng
- `GET /customers/{id}/edit` - Form sửa khách hàng
- `POST /customers/{id}/update` - Cập nhật khách hàng
- `POST /customers/{id}/delete` - Xóa khách hàng
- `GET /api/customers/{id}` - API lấy chi tiết khách hàng (JSON)

### Branch Management
- `GET /branches` - Danh sách chi nhánh
- `GET /branches/new` - Form tạo chi nhánh
- `POST /branches/create` - Tạo chi nhánh
- `GET /branches/{id}/edit` - Form sửa chi nhánh
- `POST /branches/{id}/update` - Cập nhật chi nhánh
- `POST /branches/{id}/delete` - Xóa chi nhánh
- `GET /api/branches/{id}` - API lấy chi tiết chi nhánh (JSON)

### Employee Management
- `GET /employees` - Danh sách nhân viên
- `GET /employees/new` - Form tạo nhân viên
- `POST /employees/create` - Tạo nhân viên
- `GET /employees/{id}/edit` - Form sửa nhân viên
- `POST /employees/{id}/update` - Cập nhật nhân viên
- `POST /employees/{id}/delete` - Xóa nhân viên
- `GET /api/employees/{id}` - API lấy chi tiết nhân viên (JSON)

### Account Management
- `GET /accounts` - Danh sách tài khoản
- `GET /accounts/new` - Form tạo tài khoản
- `POST /accounts/create` - Tạo tài khoản
- `GET /accounts/{id}/edit` - Form sửa tài khoản
- `POST /accounts/{id}/update` - Cập nhật tài khoản
- `POST /accounts/{id}/delete` - Xóa tài khoản
- `GET /api/accounts/{id}` - API lấy chi tiết tài khoản (JSON)

### Transaction Management
- `GET /transactions` - Danh sách giao dịch
- `GET /transactions/new` - Form tạo giao dịch
- `POST /transactions/create` - Tạo giao dịch
- `GET /api/transactions/{id}` - API lấy chi tiết giao dịch (JSON)

### Reports
- `GET /reports/employee-salary` - Báo cáo lương nhân viên
- `GET /reports/top-customers` - Top 10 khách hàng gửi tiền
- `GET /reports/credit-debt` - Danh sách tài khoản nợ
- `GET /reports/interest` - Báo cáo lãi suất
- `GET /reports/organization` - Thông tin doanh nghiệp

## 🎨 Giao diện người dùng

### Tính năng UI
- **Responsive Design** - Tương thích mobile và desktop
- **Modern UI** - Giao diện hiện đại với gradient và shadow
- **Interactive Elements** - Hover effects, transitions
- **Form Validation** - Validation real-time
- **Search & Filter** - Tìm kiếm và lọc dữ liệu
- **Pagination** - Phân trang cho danh sách lớn
- **Modal Dialogs** - Popup xác nhận và thông báo
- **Loading States** - Hiển thị trạng thái loading
- **Error Handling** - Xử lý lỗi thân thiện

### Color Scheme
- **Primary**: Gradient Blue-Purple (#667eea → #764ba2)
- **Success**: Green (#28a745)
- **Warning**: Yellow (#ffc107)
- **Danger**: Red (#dc3545)
- **Info**: Blue (#17a2b8)

## 🔒 Bảo mật

### Database Security
- **Parameterized Queries** - Tránh SQL injection
- **Connection Pooling** - Quản lý kết nối hiệu quả
- **Transaction Management** - Đảm bảo tính toàn vẹn dữ liệu

### Application Security
- **Input Validation** - Kiểm tra dữ liệu đầu vào
- **Error Handling** - Không expose thông tin nhạy cảm
- **CORS Configuration** - Cấu hình CORS phù hợp

## 📊 Performance

### Database Optimization
- **Indexes** - Index trên các cột thường query
- **Views** - View cho các báo cáo phức tạp
- **Stored Procedures** - Xử lý nghiệp vụ phức tạp

### Application Optimization
- **Connection Pooling** - Tái sử dụng kết nối database
- **Template Caching** - Cache template để tăng tốc
- **Static File Serving** - Serve static files hiệu quả

## 🧪 Testing

### Unit Tests
```bash
go test ./...
```

### Integration Tests
```bash
go test -tags=integration ./...
```

## 📝 Logging

### Log Levels
- **INFO** - Thông tin chung
- **WARN** - Cảnh báo
- **ERROR** - Lỗi
- **DEBUG** - Debug (chỉ trong development)

### Log Format
```json
{
  "timestamp": "2025-01-05T10:30:00Z",
  "level": "INFO",
  "message": "Customer created successfully",
  "customer_id": "KH001",
  "user_id": "admin"
}
```

## 🚀 Deployment

### Docker
```bash
# Build image
docker build -t bank-system .

# Run container
docker run -p 8080:8080 bank-system
```

### Production
```bash
# Build for production
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bank-system .

# Run with environment variables
DATABASE_URL="postgres://user:pass@host:port/db" ./bank-system
```

## 🤝 Contributing

1. Fork repository
2. Tạo feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Tạo Pull Request

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

## 📞 Support

- 📧 Email: support@banksystem.com
- 📱 Phone: +84 123 456 789
- 🌐 Website: https://banksystem.com

---

**© 2025 Bank System. All rights reserved.**
