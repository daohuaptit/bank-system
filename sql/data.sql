-- =============================================
--  DATABASE: Hệ thống quản lý hoạt động ngân hàng
--  MÔ TẢ: Dữ liệu mẫu cho 3 tháng (01/2025 - 03/2025)
--  YÊU CẦU: Chạy sau khi tạo bảng và trigger
-- =============================================

-- Xóa dữ liệu cũ nếu có (để tránh duplicate)
DELETE FROM Transaction;
DELETE FROM Account_Service;
DELETE FROM Customer_Phone;
DELETE FROM Employee_Phone;
DELETE FROM BankAccount;
DELETE FROM IndividualCustomer;
DELETE FROM OrganizationCustomer;
DELETE FROM Customer;
DELETE FROM Employee;
DELETE FROM Branch;
DELETE FROM BankService;
DELETE FROM AccountType;

-- === BƯỚC 1: Thêm loại tài khoản ===
INSERT INTO AccountType (AccountTypeCode, TypeName, DefaultInterestRate, Description) VALUES
('credit', 'Tài khoản tín dụng', 0.00, 'Tài khoản tín dụng cho chi tiêu'),
('debit', 'Tài khoản ghi nợ', 0.00, 'Tài khoản ghi nợ cho giao dịch hàng ngày'),
('saving', 'Tài khoản tiết kiệm', 6.50, 'Tài khoản tiết kiệm có lãi suất'),
('loan', 'Tài khoản vay', 10.50, 'Tài khoản vay với lãi suất');

-- === BƯỚC 2: Thêm chi nhánh ===
INSERT INTO Branch (BranchID, Branch_name, Address) VALUES
('CN01', 'Chi nhánh Hà Nội', '123 Lê Lợi, Quận Hoàn Kiếm, Hà Nội'),
('CN02', 'Chi nhánh TP HCM', '456 Hoàng Văn Thụ, Tân Bình, TP.HCM'),
('CN03', 'Chi nhánh Đà Nẵng', '789 Xô Viết Nghệ Tĩnh, Q1, Đà Nẵng');

-- === BƯỚC 3: Thêm nhân viên ===
INSERT INTO Employee (EmployeeID, Name, DoB, Gender, Address, Role, DateonBoard, BaseSalary, BranchID) VALUES
-- Chi nhánh CN01 Hà Nội
('NV01', 'Nguyễn Văn A', '1990-05-15', 'male', '12 Lê Lợi, Q1', 'Quản lý', '2024-01-01', 15000000, 'CN01'),
('NV02', 'Trần Thị B', '1992-08-20', 'female', '45 Nguyễn Trãi, Q5', 'Tư vấn viên', '2024-02-01', 12000000, 'CN01'),
('NV07', 'Lê Thị G', '1991-04-12', 'female', '23 Pasteur, Q1', 'Tư vấn viên', '2024-07-01', 12000000, 'CN01'),
('NV08', 'Phạm Văn H', '1989-09-18', 'male', '67 Đồng Khởi, Q1', 'Tư vấn viên', '2024-08-01', 12000000, 'CN01'),
('NV09', 'Hoàng Thị I', '1994-06-25', 'female', '89 Nguyễn Huệ, Q1', 'Tư vấn viên', '2024-09-01', 12000000, 'CN01'),
('NV10', 'Võ Văn J', '1993-11-30', 'male', '34 Lê Duẩn, Q1', 'Tư vấn viên', '2024-10-01', 12000000, 'CN01'),

-- Chi nhánh CN02 TP HCM
('NV04', 'Phạm Thị D', '1995-03-25', 'female', '90 Âu Cơ, TB', 'Quản lý', '2024-04-01', 15000000, 'CN02'),
('NV03', 'Lê Văn C', '1988-11-10', 'male', '78 Phạm Văn Hai, TB', 'Tư vấn viên', '2024-03-01', 12000000, 'CN02'),
('NV11', 'Nguyễn Thị K', '1992-01-15', 'female', '56 Cộng Hòa, TB', 'Tư vấn viên', '2024-11-01', 12000000, 'CN02'),
('NV12', 'Trần Văn L', '1990-07-22', 'male', '78 Hoàng Văn Thụ, TB', 'Tư vấn viên', '2024-12-01', 12000000, 'CN02'),
('NV13', 'Lê Thị M', '1996-02-08', 'female', '12 Trường Chinh, TB', 'Tư vấn viên', '2025-01-01', 12000000, 'CN02'),
('NV14', 'Phạm Văn N', '1987-12-14', 'male', '45 Lạc Long Quân, TB', 'Tư vấn viên', '2025-02-01', 12000000, 'CN02'),

-- Chi nhánh CN03 Đà Nẵng
('NV05', 'Hoàng Văn E', '1987-07-12', 'male', '15 Điện Biên Phủ, BT', 'Quản lý', '2024-05-01', 15000000, 'CN03'),
('NV06', 'Võ Thị F', '1993-12-08', 'female', '25 Lê Văn Việt, BT', 'Tư vấn viên', '2024-06-01', 12000000, 'CN03'),
('NV15', 'Nguyễn Văn O', '1991-08-05', 'male', '67 Xô Viết Nghệ Tĩnh, BT', 'Tư vấn viên', '2025-03-01', 12000000, 'CN03'),
('NV16', 'Trần Thị P', '1994-05-20', 'female', '89 Bạch Đằng, BT', 'Tư vấn viên', '2025-04-01', 12000000, 'CN03'),
('NV17', 'Lê Văn Q', '1989-10-12', 'male', '23 Đinh Tiên Hoàng, BT', 'Tư vấn viên', '2025-05-01', 12000000, 'CN03'),
('NV18', 'Phạm Thị R', '1995-03-28', 'female', '56 Nguyễn Thái Sơn, BT', 'Tư vấn viên', '2025-06-01', 12000000, 'CN03');

-- Cập nhật quản lý chi nhánh
UPDATE Branch SET ManagerID = 'NV01' WHERE BranchID = 'CN01';
UPDATE Branch SET ManagerID = 'NV04' WHERE BranchID = 'CN02';
UPDATE Branch SET ManagerID = 'NV05' WHERE BranchID = 'CN03';

-- === BƯỚC 4: Thêm khách hàng cá nhân ===
INSERT INTO Customer (CustomerID, CustomerType, Name, Address, Email, BranchID) VALUES
-- Khách hàng cá nhân (20 người)
('KH01', 'individual', 'Nguyễn Minh Anh', '10 Nguyễn Huệ, Q1', 'minhanh@gmail.com', 'CN01'),
('KH02', 'individual', 'Trần Đức Huy', '20 Trần Hưng Đạo, Q5', 'duchuy@yahoo.com', 'CN01'),
('KH03', 'individual', 'Lê Thị Mai', '30 Lý Tự Trọng, Q1', 'lemai@outlook.com', 'CN02'),
('KH04', 'individual', 'Phạm Văn Nam', '40 Cộng Hòa, TB', 'nampham@gmail.com', 'CN02'),
('KH05', 'individual', 'Vũ Thị Lan', '50 Nguyễn Thị Minh Khai, BT', 'lanvu@gmail.com', 'CN03'),
('KH06', 'individual', 'Đặng Văn Hùng', '60 Điện Biên Phủ, BT', 'hungdang@yahoo.com', 'CN03'),
-- Thêm khách hàng cá nhân mới
('KH07', 'individual', 'Bùi Thị Hoa', '70 Lê Văn Sỹ, Q3', 'hoabui@gmail.com', 'CN01'),
('KH08', 'individual', 'Ngô Văn Đức', '80 Nguyễn Văn Cừ, Q5', 'ducngo@yahoo.com', 'CN01'),
('KH09', 'individual', 'Đinh Thị Linh', '90 Cách Mạng Tháng 8, Q10', 'linhdinh@outlook.com', 'CN01'),
('KH10', 'individual', 'Lý Văn Tuấn', '100 Lê Đại Hành, Q11', 'tuanly@gmail.com', 'CN01'),
('KH14', 'individual', 'Võ Thị Hương', '110 Trường Chinh, TB', 'huongvo@yahoo.com', 'CN02'),
('KH15', 'individual', 'Hồ Văn Minh', '120 Hoàng Văn Thụ, TB', 'minhho@gmail.com', 'CN02'),
('KH16', 'individual', 'Dương Thị Nga', '130 Cộng Hòa, TB', 'ngaduong@outlook.com', 'CN02'),
('KH17', 'individual', 'Tôn Văn Khoa', '140 Lạc Long Quân, TB', 'khoaton@gmail.com', 'CN02'),
('KH18', 'individual', 'Chu Thị Lan', '150 Điện Biên Phủ, BT', 'lanchu@yahoo.com', 'CN03'),
('KH19', 'individual', 'Phan Văn Hải', '160 Xô Viết Nghệ Tĩnh, BT', 'haiphan@gmail.com', 'CN03'),
('KH20', 'individual', 'Lưu Thị Thu', '170 Bạch Đằng, BT', 'thuluu@outlook.com', 'CN03'),
('KH21', 'individual', 'Cao Văn Long', '180 Đinh Tiên Hoàng, BT', 'longcao@gmail.com', 'CN03'),
('KH22', 'individual', 'Đỗ Thị Mai', '190 Nguyễn Thái Sơn, BT', 'maido@yahoo.com', 'CN03'),
('KH23', 'individual', 'Vương Văn Nam', '200 Lê Văn Việt, BT', 'namvuong@gmail.com', 'CN03');

INSERT INTO IndividualCustomer (CustomerID, DoB, IDCardNumber, Occupation) VALUES
('KH01', '1985-07-12', '012345678', 'Kỹ sư phần mềm'),
('KH02', '1990-03-22', '023456789', 'Giáo viên'),
('KH03', '1987-11-05', '034567890', 'Y tá'),
('KH04', '1993-09-18', '045678901', 'Sinh viên'),
('KH05', '1988-04-15', '056789012', 'Kế toán'),
('KH06', '1991-12-03', '067890123', 'Kinh doanh'),
-- Thông tin chi tiết khách hàng cá nhân mới
('KH07', '1986-02-14', '078901234', 'Bác sĩ'),
('KH08', '1992-08-25', '089012345', 'Luật sư'),
('KH09', '1989-05-30', '090123456', 'Kiến trúc sư'),
('KH10', '1994-11-12', '101234567', 'Nhân viên văn phòng'),
('KH14', '1987-03-18', '112345678', 'Thợ cơ khí'),
('KH15', '1991-09-22', '123456789', 'Tài xế'),
('KH16', '1988-12-05', '134567890', 'Thợ điện'),
('KH17', '1993-06-15', '145678901', 'Thợ sửa chữa'),
('KH18', '1986-10-28', '156789012', 'Nội trợ'),
('KH19', '1990-04-08', '167890123', 'Bán hàng'),
('KH20', '1989-07-20', '178901234', 'Nhân viên bảo vệ'),
('KH21', '1992-01-12', '189012345', 'Thợ may'),
('KH22', '1987-11-03', '190123456', 'Đầu bếp'),
('KH23', '1994-08-16', '201234567', 'Nhân viên giao hàng');

-- === BƯỚC 5: Thêm khách hàng tổ chức ===
INSERT INTO Customer (CustomerID, CustomerType, Name, Address, Email, BranchID) VALUES
-- Khách hàng tổ chức (7 công ty)
('KH11', 'organization', 'Công ty TNHH ABC', '100 Nguyễn Đình Chiểu, Q3', 'contact@abc.vn', 'CN01'),
('KH12', 'organization', 'Công ty XYZ JSC', '200 Cách Mạng Tháng 8, Q10', 'info@xyz.com', 'CN02'),
('KH13', 'organization', 'Công ty DEF Ltd', '300 Lê Văn Việt, BT', 'info@def.com', 'CN03'),
('KH24', 'organization', 'Công ty TNHH GHI', '400 Lê Văn Sỹ, Q3', 'contact@ghi.vn', 'CN01'),
('KH25', 'organization', 'Công ty JKL Corporation', '500 Nguyễn Văn Cừ, Q5', 'info@jkl.com', 'CN01'),
('KH26', 'organization', 'Công ty MNO Group', '600 Cách Mạng Tháng 8, Q10', 'contact@mno.com', 'CN02'),
('KH27', 'organization', 'Công ty PQR Holdings', '700 Lê Đại Hành, Q11', 'info@pqr.vn', 'CN03');

INSERT INTO OrganizationCustomer (CustomerID, TaxID, Industry, DateEstablished) VALUES
('KH11', '010200001', 'Công nghệ thông tin', '2020-05-10'),
('KH12', '010300002', 'Sản xuất thực phẩm', '2018-12-03'),
('KH13', '010400003', 'Thương mại điện tử', '2021-08-15'),
('KH24', '010500004', 'Xây dựng', '2019-03-20'),
('KH25', '010600005', 'Vận tải', '2017-11-15'),
('KH26', '010700006', 'Giáo dục', '2020-09-08'),
('KH27', '010800007', 'Y tế', '2022-01-12');

-- === BƯỚC 6: Tạo tài khoản ===
-- Tắt trigger tạm thời để gán ID cụ thể
ALTER TABLE BankAccount DISABLE TRIGGER trg_set_account_id;

INSERT INTO BankAccount (AccountID, AccountTypeCode, Balance, CurrentDebt, CreditLimit, MinBalance, OpenDate, CustomerID, BranchID, OpeningEmployeeID) VALUES
-- KH01: 1 Debit, 1 Credit
('CN01-DBT-000001', 'debit', 20000000, 0, NULL, 50000, '2025-01-05', 'KH01', 'CN01', 'NV02'),
('CN01-CRD-000001', 'credit', 0, 0, 15000000, NULL, '2025-01-05', 'KH01', 'CN01', 'NV02'),

-- KH02: 1 Debit, 1 Credit
('CN01-DBT-000002', 'debit', 30000000, 0, NULL, 50000, '2025-01-10', 'KH02', 'CN01', 'NV02'),
('CN01-CRD-000002', 'credit', 0, 0, 12000000, NULL, '2025-01-10', 'KH02', 'CN01', 'NV02'),

-- KH03: 1 Debit, 1 Credit
('CN02-DBT-000001', 'debit', 15000000, 0, NULL, 50000, '2025-01-12', 'KH03', 'CN02', 'NV03'),
('CN02-CRD-000001', 'credit', 0, 0, 10000000, NULL, '2025-01-12', 'KH03', 'CN02', 'NV03'),

-- KH04: 1 Debit, 1 Credit
('CN02-DBT-000002', 'debit', 25000000, 0, NULL, 50000, '2025-01-15', 'KH04', 'CN02', 'NV03'),
('CN02-CRD-000002', 'credit', 0, 0, 8000000, NULL, '2025-01-15', 'KH04', 'CN02', 'NV03'),

-- KH05: 1 Debit, 1 Credit
('CN03-DBT-000001', 'debit', 18000000, 0, NULL, 50000, '2025-01-18', 'KH05', 'CN03', 'NV06'),
('CN03-CRD-000001', 'credit', 0, 0, 12000000, NULL, '2025-01-18', 'KH05', 'CN03', 'NV06'),

-- KH06: 1 Debit, 1 Credit
('CN03-DBT-000002', 'debit', 22000000, 0, NULL, 50000, '2025-01-20', 'KH06', 'CN03', 'NV06'),
('CN03-CRD-000002', 'credit', 0, 0, 10000000, NULL, '2025-01-20', 'KH06', 'CN03', 'NV06'),

-- KH11: 1 Saving, 1 Loan
('CN01-SAV-000001', 'saving', 100000000, 0, NULL, 100000, '2025-01-15', 'KH11', 'CN01', 'NV01'),
('CN01-LOA-000001', 'loan', 0, 0, 500000000, NULL, '2025-01-15', 'KH11', 'CN01', 'NV01'),

-- KH12: 1 Saving, 1 Loan
('CN02-SAV-000001', 'saving', 80000000, 0, NULL, 100000, '2025-01-20', 'KH12', 'CN02', 'NV04'),
('CN02-LOA-000001', 'loan', 0, 0, 300000000, NULL, '2025-01-20', 'KH12', 'CN02', 'NV04'),

-- KH13: 1 Saving, 1 Loan
('CN03-SAV-000001', 'saving', 120000000, 0, NULL, 100000, '2025-01-25', 'KH13', 'CN03', 'NV05'),
('CN03-LOA-000001', 'loan', 0, 0, 400000000, NULL, '2025-01-25', 'KH13', 'CN03', 'NV05'),

-- === TÀI KHOẢN CHO KHÁCH HÀNG CÁ NHÂN MỚI ===
-- KH07: 1 Debit, 1 Credit (có nợ)
('CN01-DBT-000003', 'debit', 15000000, 0, NULL, 50000, '2025-02-01', 'KH07', 'CN01', 'NV07'),
('CN01-CRD-000003', 'credit', 0, 5000000, 20000000, NULL, '2025-02-01', 'KH07', 'CN01', 'NV07'),

-- KH08: 1 Debit, 1 Credit (có nợ)
('CN01-DBT-000004', 'debit', 25000000, 0, NULL, 50000, '2025-02-05', 'KH08', 'CN01', 'NV08'),
('CN01-CRD-000004', 'credit', 0, 8000000, 15000000, NULL, '2025-02-05', 'KH08', 'CN01', 'NV08'),

-- KH09: 1 Debit, 1 Credit (có nợ)
('CN01-DBT-000005', 'debit', 18000000, 0, NULL, 50000, '2025-02-10', 'KH09', 'CN01', 'NV09'),
('CN01-CRD-000005', 'credit', 0, 3000000, 12000000, NULL, '2025-02-10', 'KH09', 'CN01', 'NV09'),

-- KH10: 1 Debit, 1 Credit (có nợ)
('CN01-DBT-000006', 'debit', 12000000, 0, NULL, 50000, '2025-02-15', 'KH10', 'CN01', 'NV10'),
('CN01-CRD-000006', 'credit', 0, 6000000, 10000000, NULL, '2025-02-15', 'KH10', 'CN01', 'NV10'),

-- KH14: 1 Debit, 1 Credit (có nợ)
('CN02-DBT-000003', 'debit', 20000000, 0, NULL, 50000, '2025-02-20', 'KH14', 'CN02', 'NV11'),
('CN02-CRD-000003', 'credit', 0, 4000000, 18000000, NULL, '2025-02-20', 'KH14', 'CN02', 'NV11'),

-- KH15: 1 Debit, 1 Credit (có nợ)
('CN02-DBT-000004', 'debit', 16000000, 0, NULL, 50000, '2025-02-25', 'KH15', 'CN02', 'NV12'),
('CN02-CRD-000004', 'credit', 0, 7000000, 15000000, NULL, '2025-02-25', 'KH15', 'CN02', 'NV12'),

-- KH16: 1 Debit, 1 Credit (có nợ)
('CN02-DBT-000005', 'debit', 14000000, 0, NULL, 50000, '2025-03-01', 'KH16', 'CN02', 'NV13'),
('CN02-CRD-000005', 'credit', 0, 2500000, 12000000, NULL, '2025-03-01', 'KH16', 'CN02', 'NV13'),

-- KH17: 1 Debit, 1 Credit (có nợ)
('CN02-DBT-000006', 'debit', 11000000, 0, NULL, 50000, '2025-03-05', 'KH17', 'CN02', 'NV14'),
('CN02-CRD-000006', 'credit', 0, 9000000, 10000000, NULL, '2025-03-05', 'KH17', 'CN02', 'NV14'),

-- KH18: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000003', 'debit', 19000000, 0, NULL, 50000, '2025-03-10', 'KH18', 'CN03', 'NV15'),
('CN03-CRD-000003', 'credit', 0, 3500000, 16000000, NULL, '2025-03-10', 'KH18', 'CN03', 'NV15'),

-- KH19: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000004', 'debit', 13000000, 0, NULL, 50000, '2025-03-15', 'KH19', 'CN03', 'NV16'),
('CN03-CRD-000004', 'credit', 0, 5500000, 14000000, NULL, '2025-03-15', 'KH19', 'CN03', 'NV16'),

-- KH20: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000005', 'debit', 17000000, 0, NULL, 50000, '2025-03-20', 'KH20', 'CN03', 'NV17'),
('CN03-CRD-000005', 'credit', 0, 4500000, 13000000, NULL, '2025-03-20', 'KH20', 'CN03', 'NV17'),

-- KH21: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000006', 'debit', 15000000, 0, NULL, 50000, '2025-03-25', 'KH21', 'CN03', 'NV18'),
('CN03-CRD-000006', 'credit', 0, 6500000, 11000000, NULL, '2025-03-25', 'KH21', 'CN03', 'NV18'),

-- KH22: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000007', 'debit', 12000000, 0, NULL, 50000, '2025-03-30', 'KH22', 'CN03', 'NV15'),
('CN03-CRD-000007', 'credit', 0, 7500000, 9000000, NULL, '2025-03-30', 'KH22', 'CN03', 'NV15'),

-- KH23: 1 Debit, 1 Credit (có nợ)
('CN03-DBT-000008', 'debit', 10000000, 0, NULL, 50000, '2025-04-01', 'KH23', 'CN03', 'NV16'),
('CN03-CRD-000008', 'credit', 0, 8500000, 8000000, NULL, '2025-04-01', 'KH23', 'CN03', 'NV16'),

-- === TÀI KHOẢN CHO KHÁCH HÀNG TỔ CHỨC MỚI ===
-- KH24: 1 Saving, 1 Loan (có nợ)
('CN01-SAV-000002', 'saving', 150000000, 0, NULL, 100000, '2025-02-01', 'KH24', 'CN01', 'NV01'),
('CN01-LOA-000002', 'loan', 0, 80000000, 600000000, NULL, '2025-02-01', 'KH24', 'CN01', 'NV01'),

-- KH25: 1 Saving, 1 Loan (có nợ)
('CN01-SAV-000003', 'saving', 200000000, 0, NULL, 100000, '2025-02-05', 'KH25', 'CN01', 'NV01'),
('CN01-LOA-000003', 'loan', 0, 120000000, 800000000, NULL, '2025-02-05', 'KH25', 'CN01', 'NV01'),

-- KH26: 1 Saving, 1 Loan (có nợ)
('CN02-SAV-000002', 'saving', 180000000, 0, NULL, 100000, '2025-02-10', 'KH26', 'CN02', 'NV04'),
('CN02-LOA-000002', 'loan', 0, 90000000, 700000000, NULL, '2025-02-10', 'KH26', 'CN02', 'NV04'),

-- KH27: 1 Saving, 1 Loan (có nợ)
('CN03-SAV-000002', 'saving', 220000000, 0, NULL, 100000, '2025-02-15', 'KH27', 'CN03', 'NV05'),
('CN03-LOA-000002', 'loan', 0, 150000000, 900000000, NULL, '2025-02-15', 'KH27', 'CN03', 'NV05');

-- Bật lại trigger
ALTER TABLE BankAccount ENABLE TRIGGER trg_set_account_id;

-- === BƯỚC 7: Thêm dịch vụ ngân hàng ===
INSERT INTO BankService (ServiceID, Name, Description, Fee) VALUES
('DV01', 'Mở tài khoản tín dụng', 'Phí mở tài khoản tín dụng', 50000),
('DV02', 'Vay tiêu dùng', 'Phí tư vấn vay tiêu dùng', 100000),
('DV03', 'Gửi tiết kiệm dài hạn', 'Phí đăng ký gói tiết kiệm', NULL),
('DV04', 'Chuyển khoản liên ngân hàng', 'Phí chuyển khoản', 15000),
('DV05', 'Rút tiền ATM', 'Phí rút tiền ATM', 3000);

-- === BƯỚC 8: Đăng ký dịch vụ ===
INSERT INTO Account_Service (AccountID, ServiceID, RegistrationDate) VALUES
('CN01-CRD-000001', 'DV01', '2025-01-05'),
('CN01-CRD-000002', 'DV01', '2025-01-10'),
('CN02-CRD-000001', 'DV01', '2025-01-12'),
('CN02-CRD-000002', 'DV01', '2025-01-15'),
('CN03-CRD-000001', 'DV01', '2025-01-18'),
('CN03-CRD-000002', 'DV01', '2025-01-20'),
('CN01-LOA-000001', 'DV02', '2025-01-15'),
('CN02-LOA-000001', 'DV02', '2025-01-20'),
('CN03-LOA-000001', 'DV02', '2025-01-25'),
('CN01-SAV-000001', 'DV03', '2025-01-15'),
('CN02-SAV-000001', 'DV03', '2025-01-20'),
('CN03-SAV-000001', 'DV03', '2025-01-25');

-- === BƯỚC 9: Số điện thoại ===
INSERT INTO Customer_Phone (CustomerID, Phone) VALUES
('KH01', '0901111111'), 
('KH01', '0801111111'),
('KH02', '0902222222'),
('KH03', '0903333333'),
('KH04', '0904444444'),
('KH05', '0905555555'),
('KH06', '0906666666'),
('KH11', '02833334444'),
('KH12', '02844445555'),
('KH13', '02855556666');

INSERT INTO Employee_Phone (EmployeeID, Phone) VALUES
('NV01', '0911111111'), ('NV02', '0922222222'),
('NV03', '0933333333'), ('NV04', '0944444444'),
('NV05', '0955555555'), ('NV06', '0966666666');


-- === BƯỚC 10: Giao dịch trong 3 tháng (07/2025 – 09/2025) ===
-- Tắt trigger để có thể rút tiền mà không bị kiểm tra số dư tối thiểu
ALTER TABLE Transaction DISABLE TRIGGER trg_check_min_balance;
-- === THÁNG 7/2025 ===
-- Giao dịch của KH01
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD001', 'deposit', 5000000, '2025-07-06 10:00:00', 'success', 'Gửi tiền mặt', 'CN01-DBT-000001', 'NV02'),
('GD002', 'withdraw', 2000000, '2025-07-12 14:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000001', 'NV02'),
('GD003', 'payment', 3000000, '2025-07-15 11:00:00', 'success', 'Thanh toán từ tài khoản Debit', 'CN01-CRD-000001', 'NV02'),
('GD004', 'deposit', 1000000, '2025-07-20 09:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000001', 'NV02'),
('GD005', 'withdraw', 1500000, '2025-07-25 16:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000001', 'NV02');

-- Giao dịch của KH02
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD006', 'deposit', 8000000, '2025-07-08 11:00:00', 'success', 'Gửi tiền mặt', 'CN01-DBT-000002', 'NV02'),
('GD007', 'withdraw', 3000000, '2025-07-14 15:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000002', 'NV02'),
('GD008', 'payment', 2000000, '2025-07-18 10:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN01-CRD-000002', 'NV02'),
('GD009', 'deposit', 2000000, '2025-07-22 14:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000002', 'NV02'),
('GD010', 'withdraw', 1000000, '2025-07-28 12:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000002', 'NV02');

-- Giao dịch của KH03
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD011', 'deposit', 4000000, '2025-07-10 09:30:00', 'success', 'Gửi tiền mặt', 'CN02-DBT-000001', 'NV03'),
('GD012', 'withdraw', 1500000, '2025-07-16 13:00:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000001', 'NV03'),
('GD013', 'payment', 1000000, '2025-07-20 11:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000001', 'NV03'),
('GD014', 'deposit', 3000000, '2025-07-25 10:00:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000001', 'NV03'),
('GD015', 'withdraw', 2000000, '2025-07-30 15:00:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000001', 'NV03');

-- Giao dịch của KH04
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD016', 'deposit', 6000000, '2025-07-12 08:00:00', 'success', 'Gửi tiền mặt', 'CN02-DBT-000002', 'NV03'),
('GD017', 'withdraw', 2500000, '2025-07-18 14:30:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000002', 'NV03'),
('GD018', 'payment', 1500000, '2025-07-22 12:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000002', 'NV03'),
('GD019', 'deposit', 4000000, '2025-07-27 09:00:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000002', 'NV03'),
('GD020', 'withdraw', 1800000, '2025-07-31 16:30:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000002', 'NV03');

-- Giao dịch của KH05
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD021', 'deposit', 5000000, '2025-07-15 10:30:00', 'success', 'Gửi tiền mặt', 'CN03-DBT-000001', 'NV06'),
('GD022', 'withdraw', 2000000, '2025-07-20 15:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000001', 'NV06'),
('GD023', 'payment', 1200000, '2025-07-25 11:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000001', 'NV06'),
('GD024', 'deposit', 3500000, '2025-07-28 14:00:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000001', 'NV06'),
('GD025', 'withdraw', 1500000, '2025-07-31 12:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000001', 'NV06');

-- Giao dịch của KH06
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD026', 'deposit', 7000000, '2025-07-18 09:00:00', 'success', 'Gửi tiền mặt', 'CN03-DBT-000002', 'NV06'),
('GD027', 'withdraw', 3000000, '2025-07-22 16:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000002', 'NV06'),
('GD028', 'payment', 2000000, '2025-07-26 13:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000002', 'NV06'),
('GD029', 'deposit', 4500000, '2025-07-29 11:00:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000002', 'NV06'),
('GD030', 'withdraw', 2000000, '2025-07-31 15:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000002', 'NV06');

-- Giao dịch vay của KH11
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD031', 'loan', 200000000, '2025-07-16 10:00:00', 'success', 'Vay vốn kinh doanh', 'CN01-LOA-000001', 'NV01'),
('GD032', 'payment', 20000000, '2025-07-31 11:00:00', 'success', 'Trả nợ định kỳ', 'CN01-LOA-000001', 'NV01');

-- Giao dịch vay của KH12
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD033', 'loan', 150000000, '2025-07-22 14:00:00', 'success', 'Vay vốn sản xuất', 'CN02-LOA-000001', 'NV04'),
('GD034', 'payment', 15000000, '2025-07-31 15:00:00', 'success', 'Trả nợ định kỳ', 'CN02-LOA-000001', 'NV04');

-- Giao dịch vay của KH13
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD035', 'loan', 180000000, '2025-07-28 16:00:00', 'success', 'Vay vốn mở rộng', 'CN03-LOA-000001', 'NV05'),
('GD036', 'payment', 18000000, '2025-07-31 17:00:00', 'success', 'Trả nợ định kỳ', 'CN03-LOA-000001', 'NV05');

-- === THÁNG 8/2025 ===
-- Giao dịch của KH01
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD037', 'deposit', 6000000, '2025-08-05 10:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000001', 'NV02'),
('GD038', 'withdraw', 2500000, '2025-08-10 14:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000001', 'NV02'),
('GD039', 'payment', 2000000, '2025-08-15 11:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN01-CRD-000001', 'NV02'),
('GD040', 'deposit', 2000000, '2025-08-20 09:00:00', 'success', 'Gửi tiền thưởng', 'CN01-DBT-000001', 'NV02'),
('GD041', 'withdraw', 1800000, '2025-08-25 16:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000001', 'NV02');

-- Giao dịch của KH02
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD042', 'deposit', 9000000, '2025-08-08 11:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000002', 'NV02'),
('GD043', 'withdraw', 3500000, '2025-08-12 15:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000002', 'NV02'),
('GD044', 'payment', 1500000, '2025-08-18 10:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN01-CRD-000002', 'NV02'),
('GD045', 'deposit', 3000000, '2025-08-22 14:00:00', 'success', 'Gửi tiền thưởng', 'CN01-DBT-000002', 'NV02'),
('GD046', 'withdraw', 1200000, '2025-08-28 12:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000002', 'NV02');

-- Giao dịch của KH03
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD047', 'deposit', 4500000, '2025-08-10 09:30:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000001', 'NV03'),
('GD048', 'withdraw', 1800000, '2025-08-14 13:00:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000001', 'NV03'),
('GD049', 'payment', 800000, '2025-08-20 11:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000001', 'NV03'),
('GD050', 'deposit', 3500000, '2025-08-25 10:00:00', 'success', 'Gửi tiền thưởng', 'CN02-DBT-000001', 'NV03'),
('GD051', 'withdraw', 2200000, '2025-08-28 15:00:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000001', 'NV03');

-- Giao dịch của KH04
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD052', 'deposit', 7000000, '2025-08-12 08:00:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000002', 'NV03'),
('GD053', 'withdraw', 2800000, '2025-08-16 14:30:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000002', 'NV03'),
('GD054', 'payment', 1200000, '2025-08-22 12:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000002', 'NV03'),
('GD055', 'deposit', 5000000, '2025-08-27 09:00:00', 'success', 'Gửi tiền thưởng', 'CN02-DBT-000002', 'NV03'),
('GD056', 'withdraw', 2000000, '2025-08-28 16:30:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000002', 'NV03');

-- Giao dịch của KH05
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD057', 'deposit', 5500000, '2025-08-15 10:30:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000001', 'NV06'),
('GD058', 'withdraw', 2200000, '2025-08-18 15:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000001', 'NV06'),
('GD059', 'payment', 1000000, '2025-08-25 11:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000001', 'NV06'),
('GD060', 'deposit', 4000000, '2025-08-28 14:00:00', 'success', 'Gửi tiền thưởng', 'CN03-DBT-000001', 'NV06'),
('GD061', 'withdraw', 1800000, '2025-08-28 12:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000001', 'NV06');

-- Giao dịch của KH06
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD062', 'deposit', 8000000, '2025-08-18 09:00:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000002', 'NV06'),
('GD063', 'withdraw', 3200000, '2025-08-20 16:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000002', 'NV06'),
('GD064', 'payment', 1800000, '2025-08-26 13:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000002', 'NV06'),
('GD065', 'deposit', 5000000, '2025-08-28 11:00:00', 'success', 'Gửi tiền thưởng', 'CN03-DBT-000002', 'NV06'),
('GD066', 'withdraw', 2200000, '2025-08-28 15:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000002', 'NV06');

-- Giao dịch vay của KH11
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD067', 'payment', 20000000, '2025-08-16 11:00:00', 'success', 'Trả nợ định kỳ', 'CN01-LOA-000001', 'NV01');

-- Giao dịch vay của KH12
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD068', 'payment', 15000000, '2025-08-22 15:00:00', 'success', 'Trả nợ định kỳ', 'CN02-LOA-000001', 'NV04');

-- Giao dịch vay của KH13
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD069', 'payment', 18000000, '2025-08-28 17:00:00', 'success', 'Trả nợ định kỳ', 'CN03-LOA-000001', 'NV05');

-- === THÁNG 9/2025 ===
-- Giao dịch của KH01
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD070', 'deposit', 6500000, '2025-09-05 10:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000001', 'NV02'),
('GD071', 'withdraw', 2800000, '2025-09-10 14:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000001', 'NV02'),
('GD072', 'payment', 1500000, '2025-09-15 11:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN01-CRD-000001', 'NV02'),
('GD073', 'deposit', 2500000, '2025-09-20 09:00:00', 'success', 'Gửi tiền thưởng', 'CN01-DBT-000001', 'NV02'),
('GD074', 'withdraw', 2000000, '2025-09-25 16:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000001', 'NV02');

-- Giao dịch của KH02
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD075', 'deposit', 9500000, '2025-09-08 11:00:00', 'success', 'Gửi tiền lương', 'CN01-DBT-000002', 'NV02'),
('GD076', 'withdraw', 3800000, '2025-09-12 15:30:00', 'success', 'Rút tiền mặt', 'CN01-DBT-000002', 'NV02'),
('GD077', 'payment', 1200000, '2025-09-18 10:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN01-CRD-000002', 'NV02'),
('GD078', 'deposit', 3500000, '2025-09-22 14:00:00', 'success', 'Gửi tiền thưởng', 'CN01-DBT-000002', 'NV02'),
('GD079', 'withdraw', 1500000, '2025-09-28 12:00:00', 'success', 'Rút tiền chi tiêu', 'CN01-DBT-000002', 'NV02');

-- Giao dịch của KH03
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD080', 'deposit', 4800000, '2025-09-10 09:30:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000001', 'NV03'),
('GD081', 'withdraw', 2000000, '2025-09-14 13:00:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000001', 'NV03'),
('GD082', 'payment', 700000, '2025-09-20 11:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000001', 'NV03'),
('GD083', 'deposit', 4000000, '2025-09-25 10:00:00', 'success', 'Gửi tiền thưởng', 'CN02-DBT-000001', 'NV03'),
('GD084', 'withdraw', 2500000, '2025-09-28 15:00:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000001', 'NV03');

-- Giao dịch của KH04
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD085', 'deposit', 7500000, '2025-09-12 08:00:00', 'success', 'Gửi tiền lương', 'CN02-DBT-000002', 'NV03'),
('GD086', 'withdraw', 3000000, '2025-09-16 14:30:00', 'success', 'Rút tiền mặt', 'CN02-DBT-000002', 'NV03'),
('GD087', 'payment', 1000000, '2025-09-22 12:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN02-CRD-000002', 'NV03'),
('GD088', 'deposit', 5500000, '2025-09-27 09:00:00', 'success', 'Gửi tiền thưởng', 'CN02-DBT-000002', 'NV03'),
('GD089', 'withdraw', 2200000, '2025-09-28 16:30:00', 'success', 'Rút tiền chi tiêu', 'CN02-DBT-000002', 'NV03');

-- Giao dịch của KH05
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD090', 'deposit', 6000000, '2025-09-15 10:30:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000001', 'NV06'),
('GD091', 'withdraw', 2500000, '2025-09-18 15:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000001', 'NV06'),
('GD092', 'payment', 800000, '2025-09-25 11:00:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000001', 'NV06'),
('GD093', 'deposit', 4500000, '2025-09-28 14:00:00', 'success', 'Gửi tiền thưởng', 'CN03-DBT-000001', 'NV06'),
('GD094', 'withdraw', 2000000, '2025-09-28 12:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000001', 'NV06');

-- Giao dịch của KH06
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD095', 'deposit', 8500000, '2025-09-18 09:00:00', 'success', 'Gửi tiền lương', 'CN03-DBT-000002', 'NV06'),
('GD096', 'withdraw', 3500000, '2025-09-20 16:00:00', 'success', 'Rút tiền mặt', 'CN03-DBT-000002', 'NV06'),
('GD097', 'payment', 1500000, '2025-09-26 13:30:00', 'success', 'Thanh toán thẻ tín dụng', 'CN03-CRD-000002', 'NV06'),
('GD098', 'deposit', 5500000, '2025-09-28 11:00:00', 'success', 'Gửi tiền thưởng', 'CN03-DBT-000002', 'NV06'),
('GD099', 'withdraw', 2500000, '2025-09-28 15:30:00', 'success', 'Rút tiền chi tiêu', 'CN03-DBT-000002', 'NV06');

-- Giao dịch vay của KH11
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD100', 'payment', 20000000, '2025-09-16 11:00:00', 'success', 'Trả nợ định kỳ', 'CN01-LOA-000001', 'NV01');

-- Giao dịch vay của KH12
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD101', 'payment', 15000000, '2025-09-22 15:00:00', 'success', 'Trả nợ định kỳ', 'CN02-LOA-000001', 'NV04');

-- Giao dịch vay của KH13
INSERT INTO Transaction (TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID) VALUES
('GD102', 'payment', 18000000, '2025-09-28 17:00:00', 'success', 'Trả nợ định kỳ', 'CN03-LOA-000001', 'NV05');

-- === BƯỚC 11: Áp dụng lãi suất cho các tháng ===
-- Bật lại trigger để có thể rút tiền mà không bị kiểm tra số dư tối thiểu
ALTER TABLE Transaction ENABLE TRIGGER trg_check_min_balance;

-- Gọi thủ tục tính lãi cho tháng 1
-- CALL sp_apply_monthly_interest();

-- Gọi thủ tục tính lãi cho tháng 2
-- CALL sp_apply_monthly_interest();

-- Gọi thủ tục tính lãi cho tháng 3
-- CALL sp_apply_monthly_interest();

-- === HOÀN TẤT ===
-- Thông báo hoàn thành
