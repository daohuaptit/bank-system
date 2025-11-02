-- =============================================
--  DATABASE: Hệ thống quản lý hoạt động ngân hàng (FIXED VERSION 2)
--  MÔI TRƯỜNG: PostgreSQL 14+
--  MÔ TẢ: Script tạo toàn bộ bảng và cấu trúc với thứ tự đúng và tên cột đúng
-- =============================================

-- Phần 1: TẠO CÁC KIỂU ENUM
-- =============================================

CREATE TYPE customer_type AS ENUM ('organization', 'individual');
CREATE TYPE account_type AS ENUM ('credit', 'debit', 'saving', 'loan');
CREATE TYPE transaction_state AS ENUM ('success', 'failed', 'in-progress');

-- Phần 2: TẠO CÁC BẢNG CHÍNH (KHÔNG CÓ FOREIGN KEY)
-- =============================================

-- Tạo bảng Branch trước (không có foreign key)
CREATE TABLE Branch (
  BranchID CHAR(10) PRIMARY KEY,
  Branch_name VARCHAR(100) NOT NULL,
  Address VARCHAR(255),
  ManagerID VARCHAR(10)  -- Sẽ thêm foreign key sau
);

-- Tạo bảng Employee (không có foreign key)
CREATE TABLE Employee (
  EmployeeID VARCHAR(10) PRIMARY KEY,
  Name VARCHAR(100) NOT NULL,
  DoB DATE,
  Gender VARCHAR(10) CHECK (Gender IN ('male', 'female', 'other')),
  Address VARCHAR(255),  
  Role VARCHAR(20) NOT NULL,
  DateonBoard DATE NOT NULL,
  BaseSalary DECIMAL(12,2) DEFAULT 0.00,
  BranchID VARCHAR(10) NOT NULL,
  Status VARCHAR(10) DEFAULT 'active',
  CONSTRAINT chk_employee_status CHECK (Status IN ('active', 'inactive'))
);

-- Tạo bảng Customer
CREATE TABLE Customer (
  CustomerID VARCHAR(10) PRIMARY KEY,
  CustomerType customer_type NOT NULL,
  Name VARCHAR(100) NOT NULL,
  Address VARCHAR(255),
  Email VARCHAR(100),
  BranchID VARCHAR(10) NOT NULL  -- Sẽ thêm foreign key sau
);

-- Tạo bảng AccountType
CREATE TABLE AccountType (
    AccountTypeCode VARCHAR(20) PRIMARY KEY,
    TypeName        VARCHAR(50) NOT NULL,
    DefaultInterestRate DECIMAL(5,2) NOT NULL CHECK (DefaultInterestRate >= 0),
    Description     TEXT,

    -- Ràng buộc: chỉ cho phép 4 loại tài khoản chính
    CONSTRAINT chk_account_type_code CHECK (
        AccountTypeCode IN ('credit', 'debit', 'saving', 'loan')
    ),

    -- Đảm bảo TypeName phù hợp với AccountTypeCode
    CONSTRAINT chk_type_name_consistency CHECK (
        (AccountTypeCode = 'credit' AND TypeName = 'Tài khoản tín dụng') OR
        (AccountTypeCode = 'debit'  AND TypeName = 'Tài khoản ghi nợ') OR
        (AccountTypeCode = 'saving' AND TypeName = 'Tài khoản tiết kiệm') OR
        (AccountTypeCode = 'loan'   AND TypeName = 'Tài khoản vay')
    )
);

-- Tạo bảng BankAccount
CREATE TABLE BankAccount (
    AccountID         VARCHAR(30) PRIMARY KEY,
    AccountTypeCode   VARCHAR(20) NOT NULL,
    Balance           DECIMAL(15,2) DEFAULT 0.00,
    CurrentDebt DECIMAL(15,2) DEFAULT 0.00, -- Số nợ hiện tại
    CreditLimit       DECIMAL(15,2) CHECK (CreditLimit >= 0),
    MinBalance        DECIMAL(15,2) CHECK (MinBalance >= 0),
    OpenDate          DATE NOT NULL,
    CloseDate         DATE,
    CustomerID        VARCHAR(10) NOT NULL,
    BranchID          VARCHAR(10) NOT NULL,
    OpeningEmployeeID VARCHAR(10),

    -- Ràng buộc: Ngày đóng tài khoản phải sau ngày mở tài khoản
    CONSTRAINT chk_openclose_date CHECK (
        CloseDate IS NULL OR CloseDate >= OpenDate
    ),

    -- Ràng buộc: Số dư phải lớn hơn 0
    CONSTRAINT chk_balance_non_negative CHECK (
        Balance >= 0
    ),

    -- Ràng buộc: CreditLimit chỉ áp dụng cho tài khoản tín dụng và vay
    CONSTRAINT chk_creditlimit_for_credit_loan CHECK (
        (AccountTypeCode IN ('credit', 'loan') AND CreditLimit IS NOT NULL)
        OR
        (AccountTypeCode IN ('debit', 'saving') AND CreditLimit IS NULL)
    ),

    -- Ràng buộc: MinBalance chỉ áp dụng cho Debit và Saving
    CONSTRAINT chk_minbalance_for_debit_saving CHECK (
        (AccountTypeCode IN ('debit', 'saving') AND MinBalance IS NOT NULL)
        OR
        (AccountTypeCode IN ('credit', 'loan') AND MinBalance IS NULL)
    )
);

-- Tạo bảng Transaction (sử dụng tên bảng đúng)
CREATE TABLE Transaction (
  TransactionID VARCHAR(20) PRIMARY KEY,
  TransactionType VARCHAR(20) NOT NULL 
    CHECK (TransactionType IN ('deposit', 'withdraw', 'transfer','fee-charge','payment','loan','repayment')),
  Amount DECIMAL(15,2) NOT NULL CHECK (Amount > 0),
  Date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  State transaction_state DEFAULT 'success',
  Description TEXT,
  AccountID VARCHAR(20) NOT NULL,
  EmployeeID VARCHAR(10) NOT NULL,
  FromAccountID VARCHAR(20)  -- Thêm cột này ngay từ đầu
);

-- Tạo bảng BankService
CREATE TABLE BankService (
  ServiceID VARCHAR(10) PRIMARY KEY,
  Name VARCHAR(100) NOT NULL,
  Description TEXT,
  Fee DECIMAL(10,2)
);

-- Tạo các bảng con của Customer
CREATE TABLE IndividualCustomer (
  CustomerID VARCHAR(10) PRIMARY KEY,
  DoB DATE,
  IDCardNumber VARCHAR(20) UNIQUE,
  Occupation VARCHAR(50)
);

CREATE TABLE OrganizationCustomer (
  CustomerID VARCHAR(10) PRIMARY KEY,
  TaxID VARCHAR(20) NOT NULL UNIQUE,
  Industry VARCHAR(50),
  DateEstablished DATE
);

-- Tạo các bảng liên kết N:N
CREATE TABLE Account_Service (
  AccountID VARCHAR(30),
  ServiceID VARCHAR(10),
  RegistrationDate DATE DEFAULT CURRENT_DATE,
  PRIMARY KEY (AccountID, ServiceID)
);

CREATE TABLE Customer_Phone (
  CustomerID VARCHAR(10),
  Phone VARCHAR(15),
  PRIMARY KEY (CustomerID, Phone)
);

CREATE TABLE Employee_Phone (
  EmployeeID VARCHAR(10),
  Phone VARCHAR(15),
  PRIMARY KEY (EmployeeID, Phone)
);

-- Tạo bảng EmployeeCommission (chỉ tạo 1 lần)
CREATE TABLE EmployeeCommission (
    EmployeeID VARCHAR(10),
    MonthYear DATE,  -- Chỉ lưu ngày đầu tháng
    CommissionAmount DECIMAL(12,2) DEFAULT 0.00,
    PRIMARY KEY (EmployeeID, MonthYear)
);

-- Phần 3: THÊM CÁC FOREIGN KEY
-- =============================================

-- Thêm foreign key cho Branch
ALTER TABLE Branch ADD CONSTRAINT fk_branch_manager 
    FOREIGN KEY (ManagerID) REFERENCES Employee(EmployeeID)
    ON DELETE SET NULL;

-- Thêm foreign key cho Employee
ALTER TABLE Employee ADD CONSTRAINT fk_employee_branch 
    FOREIGN KEY (BranchID) REFERENCES Branch(BranchID)
    ON DELETE SET NULL;

-- Thêm foreign key cho Customer
ALTER TABLE Customer ADD CONSTRAINT fk_customer_branch 
    FOREIGN KEY (BranchID) REFERENCES Branch(BranchID);

-- Thêm foreign key cho IndividualCustomer
ALTER TABLE IndividualCustomer ADD CONSTRAINT fk_individual_customer 
    FOREIGN KEY (CustomerID) REFERENCES Customer(CustomerID)
    ON DELETE CASCADE;

-- Thêm foreign key cho OrganizationCustomer
ALTER TABLE OrganizationCustomer ADD CONSTRAINT fk_organization_customer 
    FOREIGN KEY (CustomerID) REFERENCES Customer(CustomerID)
    ON DELETE CASCADE;

-- Thêm foreign key cho BankAccount
ALTER TABLE BankAccount ADD CONSTRAINT fk_bankaccount_accounttype 
    FOREIGN KEY (AccountTypeCode) REFERENCES AccountType(AccountTypeCode);

ALTER TABLE BankAccount ADD CONSTRAINT fk_bankaccount_customer 
    FOREIGN KEY (CustomerID) REFERENCES Customer(CustomerID);

ALTER TABLE BankAccount ADD CONSTRAINT fk_bankaccount_branch 
    FOREIGN KEY (BranchID) REFERENCES Branch(BranchID);

ALTER TABLE BankAccount ADD CONSTRAINT fk_bankaccount_employee 
    FOREIGN KEY (OpeningEmployeeID) REFERENCES Employee(EmployeeID);

-- Thêm foreign key cho Transaction
ALTER TABLE Transaction ADD CONSTRAINT fk_transaction_account 
    FOREIGN KEY (AccountID) REFERENCES BankAccount(AccountID)
    ON DELETE CASCADE;

ALTER TABLE Transaction ADD CONSTRAINT fk_transaction_employee 
    FOREIGN KEY (EmployeeID) REFERENCES Employee(EmployeeID);

ALTER TABLE Transaction ADD CONSTRAINT fk_trans_from_acc 
    FOREIGN KEY (FromAccountID) REFERENCES BankAccount(AccountID);

-- Thêm foreign key cho Account_Service
ALTER TABLE Account_Service ADD CONSTRAINT fk_as_account 
    FOREIGN KEY (AccountID) REFERENCES BankAccount(AccountID)
    ON DELETE CASCADE;

ALTER TABLE Account_Service ADD CONSTRAINT fk_as_service 
    FOREIGN KEY (ServiceID) REFERENCES BankService(ServiceID)
    ON DELETE CASCADE;

-- Thêm foreign key cho Customer_Phone
ALTER TABLE Customer_Phone ADD CONSTRAINT fk_cp_customer 
    FOREIGN KEY (CustomerID) REFERENCES Customer(CustomerID)
    ON DELETE CASCADE;

-- Thêm foreign key cho Employee_Phone
ALTER TABLE Employee_Phone ADD CONSTRAINT fk_ep_employee 
    FOREIGN KEY (EmployeeID) REFERENCES Employee(EmployeeID)
    ON DELETE CASCADE;

-- Thêm foreign key cho EmployeeCommission
ALTER TABLE EmployeeCommission ADD CONSTRAINT fk_emp_commission_employee 
    FOREIGN KEY (EmployeeID) REFERENCES Employee(EmployeeID);

-- Phần 4: TẠO CÁC INDEX
-- =============================================

CREATE INDEX idx_transaction_date ON Transaction (Date);
CREATE INDEX idx_transaction_account ON Transaction (AccountID);
CREATE INDEX idx_account_customer ON BankAccount (CustomerID);
CREATE INDEX idx_account_branch ON BankAccount (BranchID);
CREATE INDEX idx_transaction_account_date ON Transaction (AccountID, Date DESC);
CREATE INDEX idx_customer_phone ON Customer_Phone (Phone);
CREATE INDEX idx_employee_phone ON Employee_Phone (Phone);
CREATE INDEX idx_customer_name ON Customer (Name);

-- Phần 5: TẠO CÁC FUNCTION VÀ TRIGGER
-- =============================================

-- 1. Trigger để kiểm tra số lượng tài khoản tín dụng và ghi nợ của khách hàng cá nhân
CREATE OR REPLACE FUNCTION check_individual_account_limit()
RETURNS TRIGGER AS $$
DECLARE
    credit_count INT;
    debit_count  INT;
    cust_type    customer_type;
BEGIN
    -- Kiểm tra loại khách hàng
    SELECT CustomerType INTO cust_type
    FROM Customer
    WHERE CustomerID = NEW.CustomerID;

    IF cust_type = 'individual' THEN
        -- Đếm số tài khoản Credit hiện có
        SELECT COUNT(*) INTO credit_count
        FROM BankAccount
        WHERE CustomerID = NEW.CustomerID 
          AND AccountTypeCode = 'credit';

        -- Đếm số tài khoản Debit hiện có
        SELECT COUNT(*) INTO debit_count
        FROM BankAccount
        WHERE CustomerID = NEW.CustomerID 
          AND AccountTypeCode = 'debit';

        -- Kiểm tra vượt giới hạn
        IF NEW.AccountTypeCode = 'credit' AND credit_count >= 2 THEN
            RAISE EXCEPTION 'Error: Individual customer can only open a maximum of 2 credit accounts.';
        ELSIF NEW.AccountTypeCode = 'debit' AND debit_count >= 3 THEN
            RAISE EXCEPTION 'Error: Individual customer can only open a maximum of 3 debit accounts.';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Gắn trigger vào bảng BankAccount
CREATE TRIGGER trg_check_individual_limit
BEFORE INSERT ON BankAccount
FOR EACH ROW
EXECUTE FUNCTION check_individual_account_limit();

-- 2. Trigger: Kiểm tra giới hạn tài khoản cho khách hàng tổ chức
CREATE OR REPLACE FUNCTION check_organization_account_limit()
RETURNS TRIGGER AS $$
DECLARE
    saving_count INT;
    loan_count   INT;
    cust_type    customer_type;
BEGIN
    SELECT CustomerType INTO cust_type
    FROM Customer
    WHERE CustomerID = NEW.CustomerID;

    IF cust_type = 'organization' THEN
        -- Kiểm tra nếu đang thêm tài khoản Saving
        IF NEW.AccountTypeCode = 'saving' THEN
            SELECT COUNT(*) INTO saving_count
            FROM BankAccount
            WHERE CustomerID = NEW.CustomerID 
              AND AccountTypeCode = 'saving';
            IF saving_count > 0 THEN
                RAISE EXCEPTION 'Error: Organization customer can only open a maximum of 1 saving account.';
            END IF;
        END IF;

        -- Kiểm tra nếu đang thêm tài khoản Loan
        IF NEW.AccountTypeCode = 'loan' THEN
            SELECT COUNT(*) INTO loan_count
            FROM BankAccount
            WHERE CustomerID = NEW.CustomerID 
              AND AccountTypeCode = 'loan';
            IF loan_count > 0 THEN
                RAISE EXCEPTION 'Error: Organization customer can only open a maximum of 1 loan account.';
            END IF;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Gắn trigger
CREATE TRIGGER trg_check_organization_limit
BEFORE INSERT ON BankAccount
FOR EACH ROW
EXECUTE FUNCTION check_organization_account_limit();

-- 3. Trigger: Kiểm tra tổng nợ ≤ hạn mức tín dụng
CREATE OR REPLACE FUNCTION check_credit_limit()
RETURNS TRIGGER AS $$
DECLARE
    current_debt     DECIMAL(15,2) := 0;
    credit_limit     DECIMAL(15,2);
    account_type     account_type;
BEGIN
    -- Chỉ áp dụng cho giao dịch phát sinh nợ trên tài khoản Credit/Loan
    SELECT AccountTypeCode INTO account_type
    FROM BankAccount
    WHERE AccountID = NEW.AccountID;

    IF account_type IN ('credit', 'loan') THEN
        -- Tính tổng nợ hiện tại (giao dịch thành công)
        SELECT COALESCE(SUM(Amount), 0) INTO current_debt
        FROM Transaction
        WHERE AccountID = NEW.AccountID
          AND State = 'success'
          AND TransactionType IN ('payment', 'loan');

        -- Lấy hạn mức
        SELECT CreditLimit INTO credit_limit
        FROM BankAccount
        WHERE AccountID = NEW.AccountID;

        -- Kiểm tra: nợ hiện tại + giao dịch mới > limit?
        IF (current_debt + NEW.Amount) > credit_limit THEN
            RAISE EXCEPTION 'Error: Exceeds credit limit (%). Expected debt: %', 
                            credit_limit, current_debt + NEW.Amount;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Gắn trigger
CREATE TRIGGER trg_check_credit_limit
BEFORE INSERT ON Transaction
FOR EACH ROW
WHEN (NEW.TransactionType IN ('payment', 'loan'))
EXECUTE FUNCTION check_credit_limit();

-- 4. Trigger: Cập nhật số dư sau thanh toán tín dụng
CREATE OR REPLACE FUNCTION update_balance_after_payment()
RETURNS TRIGGER AS $$
BEGIN
    -- Cập nhật lại Balance (số dư = tổng các giao dịch thành công)
    UPDATE BankAccount
    SET Balance = (
        SELECT COALESCE(SUM(
            CASE 
                WHEN t.TransactionType IN ('loan', 'payment') THEN t.Amount
                ELSE 0 
            END
        ), 0)
        FROM Transaction t
        WHERE t.AccountID = NEW.AccountID
          AND t.State = 'success'
    )
    WHERE AccountID = NEW.AccountID;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Gắn trigger sau khi chèn giao dịch thành công
CREATE TRIGGER trg_update_balance_after_payment
AFTER INSERT ON Transaction
FOR EACH ROW
WHEN (NEW.State = 'success')
EXECUTE FUNCTION update_balance_after_payment();

-- 5. Trigger: Kiểm tra số dư tối thiểu khi thanh toán từ tài khoản Debit
CREATE OR REPLACE FUNCTION check_min_balance_before_withdraw()
RETURNS TRIGGER AS $$
DECLARE
    current_balance DECIMAL(15,2);
    min_balance     DECIMAL(15,2);
    new_balance     DECIMAL(15,2);
    acc_type        account_type;
BEGIN
    -- Lấy loại tài khoản
    SELECT AccountTypeCode INTO acc_type
    FROM BankAccount
    WHERE AccountID = NEW.AccountID;

    -- Chỉ kiểm tra với tài khoản Debit/Saving
    IF acc_type IN ('debit', 'saving') THEN
        SELECT Balance, MinBalance INTO current_balance, min_balance
        FROM BankAccount
        WHERE AccountID = NEW.AccountID;

        new_balance := current_balance - NEW.Amount;

        IF new_balance < min_balance THEN
            RAISE EXCEPTION 'Error: Balance after transaction (%s) is less than minimum balance (%s).', 
                            new_balance, min_balance;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Gắn trigger
CREATE TRIGGER trg_check_min_balance
BEFORE INSERT ON Transaction
FOR EACH ROW
WHEN (NEW.TransactionType IN ('withdraw', 'payment'))
EXECUTE FUNCTION check_min_balance_before_withdraw();

-- 6. FUNCTION: Tính và áp dụng lãi hàng tháng
CREATE OR REPLACE PROCEDURE sp_apply_monthly_interest()
LANGUAGE plpgsql
AS $$
DECLARE
    rec RECORD;
    interest_amount DECIMAL(15,2);
    trans_id VARCHAR(20);
BEGIN
    -- Duyệt qua tất cả tài khoản có lãi suất
    FOR rec IN 
        SELECT AccountID, Balance, DefaultInterestRate, AccountTypeCode 
        FROM BankAccount ba
        JOIN AccountType at ON ba.AccountTypeCode = at.AccountTypeCode
        WHERE ba.AccountTypeCode IN ('saving', 'loan') AND ba.Balance > 0
    LOOP
        -- Lãi = số dư × (lãi suất năm / 12)
        interest_amount := rec.Balance * (rec.DefaultInterestRate / 100) / 12;

        -- Làm tròn đến 2 chữ số
        interest_amount := ROUND(interest_amount, 2);

        -- Tạo mã giao dịch lãi
        trans_id := 'INTR-' || rec.AccountID || '-' || TO_CHAR(CURRENT_DATE, 'YYYYMM');

        -- Chèn giao dịch lãi
        INSERT INTO Transaction (
            TransactionID, TransactionType, Amount, Date, State, Description, AccountID, EmployeeID
        )
        VALUES (
            trans_id,
            CASE WHEN rec.AccountTypeCode = 'saving' THEN 'deposit' ELSE 'loan' END,
            interest_amount,
            CURRENT_TIMESTAMP,
            'success',
            'Monthly interest',
            rec.AccountID,
            'SYS001'  -- System employee
        )
        ON CONFLICT (TransactionID) DO NOTHING; -- Tránh trùng nếu chạy nhiều lần

        -- Cập nhật số dư (sẽ được trigger tự động xử lý)
    END LOOP;

    RAISE NOTICE 'Monthly interest applied to % accounts.', FOUND;
END;
$$;

-- 7. FUNCTION sinh số serial tự động
CREATE OR REPLACE FUNCTION generate_account_serial(branch_id VARCHAR, acc_type VARCHAR)
RETURNS VARCHAR AS $$
DECLARE
    serial INT;
BEGIN
    SELECT COALESCE(MAX(CAST(SUBSTRING(AccountID FROM '[^-]+$') AS INT)), 0) + 1
    INTO serial
    FROM BankAccount
    WHERE AccountID LIKE branch_id || '-' || UPPER(LEFT(acc_type,3)) || '-%';

    RETURN LPAD(serial::TEXT, 6, '0'); -- Format: 000123
END;
$$ LANGUAGE plpgsql;

-- TRIGGER tự động tạo AccountID
CREATE OR REPLACE FUNCTION set_account_id()
RETURNS TRIGGER AS $$
DECLARE
    short_type VARCHAR(3);
    serial     VARCHAR(6);
BEGIN
    -- Rút gọn loại tài khoản: Credit → CRD, Debit → DBT, v.v.
    short_type := CASE NEW.AccountTypeCode
        WHEN 'credit' THEN 'CRD'
        WHEN 'debit'  THEN 'DBT'
        WHEN 'saving' THEN 'SAV'
        WHEN 'loan'   THEN 'LOA'
        ELSE 'UNK'
    END;

    -- Sinh serial
    serial := generate_account_serial(NEW.BranchID, NEW.AccountTypeCode);

    -- Gán AccountID
    NEW.AccountID := NEW.BranchID || '-' || short_type || '-' || serial;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_set_account_id
BEFORE INSERT ON BankAccount
FOR EACH ROW
WHEN (NEW.AccountID IS NULL)
EXECUTE FUNCTION set_account_id();

-- 8. PROCEDURE: Tính hoa hồng theo tháng
CREATE OR REPLACE PROCEDURE sp_calculate_employee_commission(target_month DATE)
LANGUAGE plpgsql
AS $$
DECLARE
    emp RECORD;
    commission DECIMAL(12,2) := 0;
    base_balance DECIMAL(15,2);
BEGIN
    FOR emp IN 
        SELECT e.EmployeeID, ba.AccountID, ba.AccountTypeCode, ba.Balance
        FROM Employee e
        JOIN BankAccount ba ON e.EmployeeID = ba.OpeningEmployeeID
        WHERE DATE_TRUNC('month', ba.OpenDate) = DATE_TRUNC('month', target_month)
    LOOP
        IF emp.AccountTypeCode = 'credit' THEN
            commission := commission + 500000;
        ELSIF emp.AccountTypeCode = 'debit' THEN
            commission := commission + (emp.Balance * 0.01); -- 1% số tiền gửi ban đầu
        ELSIF emp.AccountTypeCode = 'loan' THEN
            commission := commission + (emp.Balance * 0.0005); -- 0.05% số tiền vay
        END IF;
    END LOOP;

    -- Lưu vào bảng hoa hồng
    INSERT INTO EmployeeCommission (EmployeeID, MonthYear, CommissionAmount)
    VALUES (emp.EmployeeID, DATE_TRUNC('month', target_month), commission)
    ON CONFLICT (EmployeeID, MonthYear) 
    DO UPDATE SET CommissionAmount = EXCLUDED.CommissionAmount;

    RAISE NOTICE 'Commission calculated for employee % in month %', emp.EmployeeID, target_month;
END;
$$;

-- 9. Trigger cập nhật số dư tài khoản nguồn (nếu là Debit)
CREATE OR REPLACE FUNCTION update_debit_balance_after_payment()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.TransactionType = 'payment' THEN
        -- Giả sử có AccountID_Source (mở rộng Transaction)
        -- Hoặc dùng Description để phân tích
        -- Ở đây giả định có cột FromAccountID
        IF EXISTS (
            SELECT 1 FROM BankAccount 
            WHERE AccountID = NEW.FromAccountID AND AccountTypeCode = 'debit'
        ) THEN
            UPDATE BankAccount 
            SET Balance = Balance - NEW.Amount
            WHERE AccountID = NEW.FromAccountID;
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Phần 6: TẠO CÁC VIEW
-- =============================================

-- VIEW: Tổng lãi thu được từ tài khoản vay và tín dụng
CREATE OR REPLACE VIEW vw_total_interest_income AS
SELECT 
    SUM(t.Amount) AS TotalInterestIncome
FROM Transaction t
JOIN BankAccount a ON t.AccountID = a.AccountID
WHERE t.TransactionType IN ('loan')
  AND t.Description ILIKE '%interest%'
  AND t.State = 'success';

-- VIEW: Tổng lãi thu được từ tài khoản gửi tiền và tài khoản Debit
CREATE OR REPLACE VIEW vw_total_interest_expense AS
SELECT 
    SUM(t.Amount) AS TotalInterestExpense
FROM Transaction t
JOIN BankAccount a ON t.AccountID = a.AccountID
WHERE t.TransactionType = 'deposit'
  AND a.AccountTypeCode IN ('saving', 'debit')
  AND t.Description ILIKE '%interest%'
  AND t.State = 'success';

-- VIEW: Top 10 KH gửi tiền nhiều nhất
CREATE OR REPLACE VIEW vw_top10_customers_by_deposit AS
SELECT 
    c.CustomerID,
    c.Name,
    SUM(b.Balance) AS TotalDeposit
FROM Customer c
JOIN BankAccount b ON c.CustomerID = b.CustomerID
WHERE b.AccountTypeCode IN ('debit', 'saving')
GROUP BY c.CustomerID, c.Name
ORDER BY TotalDeposit DESC
LIMIT 10;

-- VIEW: Nợ hiện tại theo tài khoản tín dụng
CREATE OR REPLACE VIEW vw_credit_account_debt AS
SELECT 
    a.AccountID,
    c.Name AS CustomerName,
    a.Balance AS CurrentBalance,
    a.CreditLimit,
    (a.CreditLimit - a.Balance) AS AvailableCredit
FROM BankAccount a
JOIN Customer c ON a.CustomerID = c.CustomerID
WHERE a.AccountTypeCode = 'credit'
ORDER BY (a.CreditLimit - a.Balance) ASC;

-- === HOÀN TẤT ===
-- ✅ Toàn bộ CSDL đã được khởi tạo thành công với cấu trúc đã sửa.