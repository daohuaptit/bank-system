-- =============================================
--  DATABASE: Hệ thống quản lý hoạt động ngân hàng
--  MÔI TRƯỜNG: PostgreSQL 14+
--  MÔ TẢ: Script xóa toàn bộ cấu trúc database (bảng, view, function, trigger, type, index)
-- =============================================

-- Phần 1: XÓA CÁC VIEW
-- =============================================

DROP VIEW IF EXISTS vw_credit_account_debt CASCADE;
DROP VIEW IF EXISTS vw_top10_customers_by_deposit CASCADE;
DROP VIEW IF EXISTS vw_total_interest_expense CASCADE;
DROP VIEW IF EXISTS vw_total_interest_income CASCADE;

-- Phần 2: XÓA CÁC TRIGGER
-- =============================================

DROP TRIGGER IF EXISTS trg_check_min_balance ON "Transaction" CASCADE;
DROP TRIGGER IF EXISTS trg_update_balance_after_payment ON "Transaction" CASCADE;
DROP TRIGGER IF EXISTS trg_check_credit_limit ON "Transaction" CASCADE;
DROP TRIGGER IF EXISTS trg_check_organization_limit ON BankAccount CASCADE;
DROP TRIGGER IF EXISTS trg_check_individual_limit ON BankAccount CASCADE;
DROP TRIGGER IF EXISTS trg_set_account_id ON BankAccount CASCADE;

-- Phần 3: XÓA CÁC FUNCTION VÀ PROCEDURE
-- =============================================

DROP FUNCTION IF EXISTS check_min_balance_before_withdraw() CASCADE;
DROP FUNCTION IF EXISTS update_balance_after_payment() CASCADE;
DROP FUNCTION IF EXISTS check_credit_limit() CASCADE;
DROP FUNCTION IF EXISTS check_organization_account_limit() CASCADE;
DROP FUNCTION IF EXISTS check_individual_account_limit() CASCADE;
DROP FUNCTION IF EXISTS set_account_id() CASCADE;
DROP FUNCTION IF EXISTS generate_account_serial(VARCHAR, VARCHAR) CASCADE;
DROP PROCEDURE IF EXISTS sp_apply_monthly_interest() CASCADE;
DROP PROCEDURE IF EXISTS sp_calculate_employee_commission(DATE) CASCADE;
DROP FUNCTION IF EXISTS update_debit_balance_after_payment() CASCADE;

-- Phần 4: XÓA CÁC INDEX
-- =============================================

DROP INDEX IF EXISTS idx_customer_name CASCADE;
DROP INDEX IF EXISTS idx_employee_phone CASCADE;
DROP INDEX IF EXISTS idx_customer_phone CASCADE;
DROP INDEX IF EXISTS idx_transaction_account_date CASCADE;
DROP INDEX IF EXISTS idx_account_branch CASCADE;
DROP INDEX IF EXISTS idx_account_customer CASCADE;
DROP INDEX IF EXISTS idx_transaction_account CASCADE;
DROP INDEX IF EXISTS idx_transaction_date CASCADE;

-- Phần 5: XÓA CÁC BẢNG (theo thứ tự ngược lại để tránh lỗi foreign key)
-- =============================================

-- Xóa bảng EmployeeCommission (bảng phụ được tạo trong procedure)
DROP TABLE IF EXISTS EmployeeCommission CASCADE;

-- Xóa các bảng liên kết N:N
DROP TABLE IF EXISTS Employee_Phone CASCADE;
DROP TABLE IF EXISTS Customer_Phone CASCADE;
DROP TABLE IF EXISTS Account_Service CASCADE;

-- Xóa bảng BankService
DROP TABLE IF EXISTS BankService CASCADE;

-- Xóa bảng Transaction (có foreign key đến BankAccount và Employee)
DROP TABLE IF EXISTS "Transaction" CASCADE;

-- Xóa bảng BankAccount (có foreign key đến AccountType, Customer, Branch, Employee)
DROP TABLE IF EXISTS BankAccount CASCADE;

-- Xóa bảng AccountType
DROP TABLE IF EXISTS AccountType CASCADE;

-- Xóa các bảng con của Customer
DROP TABLE IF EXISTS OrganizationCustomer CASCADE;
DROP TABLE IF EXISTS IndividualCustomer CASCADE;

-- Xóa bảng Customer (có foreign key đến Branch)
DROP TABLE IF EXISTS Customer CASCADE;

-- Xóa bảng Employee (có foreign key đến Branch)
DROP TABLE IF EXISTS Employee CASCADE;

-- Xóa bảng Branch (bảng gốc)
DROP TABLE IF EXISTS Branch CASCADE;

-- Phần 6: XÓA CÁC KIỂU DỮ LIỆU ENUM
-- =============================================

DROP TYPE IF EXISTS transaction_state CASCADE;
DROP TYPE IF EXISTS account_type CASCADE;
DROP TYPE IF EXISTS customer_type CASCADE;

-- Phần 7: XÓA CÁC SCHEMA VÀ EXTENSION (nếu có)
-- =============================================

-- Xóa các extension nếu đã cài đặt
-- DROP EXTENSION IF EXISTS "uuid-ossp" CASCADE;
-- DROP EXTENSION IF EXISTS "pgcrypto" CASCADE;

-- Phần 8: XÓA CÁC SEQUENCE (nếu có)
-- =============================================

-- Xóa các sequence nếu đã tạo
-- DROP SEQUENCE IF EXISTS seq_customer_id CASCADE;
-- DROP SEQUENCE IF EXISTS seq_employee_id CASCADE;
-- DROP SEQUENCE IF EXISTS seq_branch_id CASCADE;

-- Phần 9: XÓA CÁC DOMAIN (nếu có)
-- =============================================

-- Xóa các domain nếu đã tạo
-- DROP DOMAIN IF EXISTS email_domain CASCADE;
-- DROP DOMAIN IF EXISTS phone_domain CASCADE;

-- Phần 10: XÓA CÁC ROLE VÀ USER (nếu có)
-- =============================================

-- Xóa các role nếu đã tạo
-- DROP ROLE IF EXISTS bank_admin CASCADE;
-- DROP ROLE IF EXISTS bank_employee CASCADE;
-- DROP ROLE IF EXISTS bank_customer CASCADE;

-- Phần 11: XÓA CÁC TABLESPACE (nếu có)
-- =============================================

-- Xóa các tablespace nếu đã tạo
-- DROP TABLESPACE IF EXISTS bank_data CASCADE;
-- DROP TABLESPACE IF EXISTS bank_index CASCADE;

-- === HOÀN TẤT ===
-- ✅ Toàn bộ cấu trúc CSDL đã được xóa thành công.
-- Database đã được trả về trạng thái ban đầu.

-- Lưu ý: 
-- 1. Script này sẽ xóa TOÀN BỘ dữ liệu và cấu trúc
-- 2. Chạy script này sẽ không thể hoàn tác
-- 3. Đảm bảo backup dữ liệu trước khi chạy
-- 4. Kiểm tra lại các dependency trước khi xóa
