package v1

import (
	"bank-system/models"
	"fmt"
)

// TransactionHandler chứa các hàm xử lý giao dịch
type TransactionProcessor struct {
	accountRepo     models.AccountRepository
	transactionRepo models.TransactionRepository
}

// NewTransactionProcessor tạo instance mới
func NewTransactionProcessor(accountRepo models.AccountRepository, transactionRepo models.TransactionRepository) *TransactionProcessor {
	return &TransactionProcessor{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

// ProcessTransaction xử lý giao dịch dựa trên loại
func (tp *TransactionProcessor) ProcessTransaction(transaction *models.Transaction) error {
	// Lấy thông tin tài khoản
	account, err := tp.accountRepo.GetByID(transaction.AccountID)
	if err != nil {
		return fmt.Errorf("không tìm thấy tài khoản: %w", err)
	}
	fmt.Println("Account: ", account)
	// Lấy loại tài khoản từ AccountID
	accountType, err := GetAccountTypeFromID(transaction.AccountID)
	if err != nil {
		return fmt.Errorf("không thể xác định loại tài khoản: %w", err)
	}

	// Validate giao dịch
	if err := ValidateTransaction(accountType, transaction.TransactionType); err != nil {
		return err
	}
	fmt.Println("AccountType: ", accountType)
	fmt.Println("TransactionType: ", transaction.TransactionType)
	// Xử lý theo loại giao dịch
	switch transaction.TransactionType {
	case "deposit":
		return tp.call_deposit(transaction, account)
	case "withdraw":
		return tp.call_withdraw(transaction, account)
	case "transfer":
		return tp.call_transfer(transaction, account)
	case "payment":
		return tp.call_payment(transaction, account)
	case "loan":
		return tp.call_loan(transaction, account)
	case "repayment":
		return tp.call_repayment(transaction, account)
	case "fee-charge":
		return tp.call_fee_charge(transaction, account)
	default:
		return fmt.Errorf("loại giao dịch không được hỗ trợ: %s", transaction.TransactionType)
	}
}

// call_deposit xử lý giao dịch nạp tiền
func (tp *TransactionProcessor) call_deposit(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Nạp tiền: tăng balance
	newBalance := account.Balance.Float64 + transaction.Amount
	fmt.Println("NewBalance: ", newBalance)
	// Cập nhật balance trong database
	if err := tp.updateAccountBalance(transaction.AccountID, newBalance); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: " + err.Error()
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật số dư: %w", err)
	}
	fmt.Println("giao dịch thành công")
	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Nạp tiền thành công"
	return tp.transactionRepo.Create(transaction)
}

// call_withdraw xử lý giao dịch rút tiền
func (tp *TransactionProcessor) call_withdraw(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Kiểm tra số dư
	if account.Balance.Float64 < transaction.Amount {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Số dư không đủ"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("số dư không đủ để rút tiền")
	}

	// Kiểm tra số dư tối thiểu (nếu có)
	if account.MinBalance.Valid && account.MinBalance.Float64 > 0 {
		newBalance := account.Balance.Float64 - transaction.Amount
		if newBalance < account.MinBalance.Float64 {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += fmt.Sprintf(" - Thất bại: Số dư sau giao dịch (%v) nhỏ hơn số dư tối thiểu (%v)", newBalance, account.MinBalance.Float64)
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("số dư sau giao dịch nhỏ hơn số dư tối thiểu")
		}
	}

	// Rút tiền: giảm balance
	newBalance := account.Balance.Float64 - transaction.Amount

	// Cập nhật balance trong database
	if err := tp.updateAccountBalance(transaction.AccountID, newBalance); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: " + err.Error()
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật số dư: %w", err)
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Rút tiền thành công"
	return tp.transactionRepo.Create(transaction)
}

// call_transfer xử lý giao dịch chuyển khoản
func (tp *TransactionProcessor) call_transfer(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Lấy thông tin tài khoản đích
	toAccount, err := tp.accountRepo.GetByID(transaction.AccountID)
	if err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Không tìm thấy tài khoản đích"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không tìm thấy tài khoản đích: %w", err)
	}

	// Lấy thông tin tài khoản nguồn
	fromAccount, err := tp.accountRepo.GetByID(*transaction.FromAccountID)
	if err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Không tìm thấy tài khoản nguồn"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không tìm thấy tài khoản nguồn: %w", err)
	}

	// Kiểm tra số dư tài khoản nguồn
	if fromAccount.Balance.Float64 < transaction.Amount {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Số dư tài khoản nguồn không đủ"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("số dư tài khoản nguồn không đủ")
	}

	// Kiểm tra số dư tối thiểu tài khoản nguồn
	if fromAccount.MinBalance.Valid && fromAccount.MinBalance.Float64 > 0 {
		newFromBalance := fromAccount.Balance.Float64 - transaction.Amount
		if newFromBalance < fromAccount.MinBalance.Float64 {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += fmt.Sprintf(" - Thất bại: Số dư sau giao dịch (%v) nhỏ hơn số dư tối thiểu (%v)", newFromBalance, fromAccount.MinBalance.Float64)
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("số dư sau giao dịch nhỏ hơn số dư tối thiểu")
		}
	}

	// Cập nhật số dư tài khoản nguồn (giảm)
	newFromBalance := fromAccount.Balance.Float64 - transaction.Amount
	if err := tp.updateAccountBalance(*transaction.FromAccountID, newFromBalance); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Không thể cập nhật tài khoản nguồn"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật tài khoản nguồn: %w", err)
	}

	// Cập nhật số dư tài khoản đích (tăng)
	newToBalance := toAccount.Balance.Float64 + transaction.Amount
	if err := tp.updateAccountBalance(transaction.AccountID, newToBalance); err != nil {
		// Rollback tài khoản nguồn
		tp.updateAccountBalance(*transaction.FromAccountID, fromAccount.Balance.Float64)
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Không thể cập nhật tài khoản đích"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật tài khoản đích: %w", err)
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += fmt.Sprintf(" - Chuyển khoản thành công từ %s đến %s", *transaction.FromAccountID, transaction.AccountID)
	return tp.transactionRepo.Create(transaction)
}

// call_payment xử lý giao dịch thanh toán (tài khoản tín dụng)
func (tp *TransactionProcessor) call_payment(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Kiểm tra hạn mức tín dụng
	if !account.CreditLimit.Valid {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Tài khoản không có hạn mức tín dụng"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("tài khoản không có hạn mức tín dụng")
	}

	// Tính số dư nợ mới
	newDebt := account.Balance.Float64 + transaction.Amount

	// Kiểm tra vượt hạn mức
	if newDebt > account.CreditLimit.Float64 {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += fmt.Sprintf(" - Thất bại: Vượt hạn mức tín dụng (nợ mới: %v, hạn mức: %v)", newDebt, account.CreditLimit.Float64)
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("thanh toán vượt hạn mức tín dụng")
	}

	// Cập nhật số dư nợ
	if err := tp.updateAccountBalance(transaction.AccountID, newDebt); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: " + err.Error()
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật số dư nợ: %w", err)
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Thanh toán thành công"
	return tp.transactionRepo.Create(transaction)
}

// call_loan xử lý giao dịch vay tiền
func (tp *TransactionProcessor) call_loan(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Kiểm tra hạn mức tín dụng
	if !account.CreditLimit.Valid {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Tài khoản không có hạn mức vay"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("tài khoản không có hạn mức vay")
	}

	// Tính số dư nợ mới
	newDebt := account.Balance.Float64 + transaction.Amount

	// Kiểm tra vượt hạn mức
	if newDebt > account.CreditLimit.Float64 {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += fmt.Sprintf(" - Thất bại: Vượt hạn mức vay (nợ mới: %v, hạn mức: %v)", newDebt, account.CreditLimit.Float64)
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("vay tiền vượt hạn mức")
	}

	// Cập nhật số dư nợ
	if err := tp.updateAccountBalance(transaction.AccountID, newDebt); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: " + err.Error()
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật số dư nợ: %w", err)
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Vay tiền thành công"
	return tp.transactionRepo.Create(transaction)
}

// call_repayment xử lý giao dịch trả nợ
func (tp *TransactionProcessor) call_repayment(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Kiểm tra số dư nợ
	if account.Balance.Float64 <= 0 {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Tài khoản không có nợ để trả"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("tài khoản không có nợ để trả")
	}

	// Tính số dư nợ mới
	newDebt := account.Balance.Float64 - transaction.Amount
	if newDebt < 0 {
		newDebt = 0 // Không cho phép số dư âm
	}

	// Cập nhật số dư nợ
	if err := tp.updateAccountBalance(transaction.AccountID, newDebt); err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: " + err.Error()
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể cập nhật số dư nợ: %w", err)
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Trả nợ thành công"
	return tp.transactionRepo.Create(transaction)
}

// call_fee_charge xử lý giao dịch phí dịch vụ
func (tp *TransactionProcessor) call_fee_charge(transaction *models.Transaction, account *models.BankAccountWithDetails) error {
	// Lấy loại tài khoản
	accountType, err := GetAccountTypeFromID(transaction.AccountID)
	if err != nil {
		// Ghi giao dịch thất bại
		transaction.State = "failed"
		transaction.Description += " - Thất bại: Không thể xác định loại tài khoản"
		tp.transactionRepo.Create(transaction)
		return fmt.Errorf("không thể xác định loại tài khoản: %w", err)
	}

	// Xử lý theo loại tài khoản
	if accountType == "credit" || accountType == "loan" {
		// Tài khoản tín dụng/vay: tăng số dư nợ
		newDebt := account.Balance.Float64 + transaction.Amount

		// Kiểm tra hạn mức (nếu có)
		if account.CreditLimit.Valid && newDebt > account.CreditLimit.Float64 {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += fmt.Sprintf(" - Thất bại: Vượt hạn mức tín dụng (nợ mới: %v, hạn mức: %v)", newDebt, account.CreditLimit.Float64)
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("phí dịch vụ vượt hạn mức tín dụng")
		}

		// Cập nhật số dư nợ
		if err := tp.updateAccountBalance(transaction.AccountID, newDebt); err != nil {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += " - Thất bại: " + err.Error()
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("không thể cập nhật số dư nợ: %w", err)
		}
	} else {
		// Tài khoản ghi nợ/tiết kiệm: giảm số dư
		if account.Balance.Float64 < transaction.Amount {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += " - Thất bại: Số dư không đủ để trả phí"
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("số dư không đủ để trả phí dịch vụ")
		}

		// Kiểm tra số dư tối thiểu
		if account.MinBalance.Valid && account.MinBalance.Float64 > 0 {
			newBalance := account.Balance.Float64 - transaction.Amount
			if newBalance < account.MinBalance.Float64 {
				// Ghi giao dịch thất bại
				transaction.State = "failed"
				transaction.Description += fmt.Sprintf(" - Thất bại: Số dư sau giao dịch (%v) nhỏ hơn số dư tối thiểu (%v)", newBalance, account.MinBalance.Float64)
				tp.transactionRepo.Create(transaction)
				return fmt.Errorf("số dư sau giao dịch nhỏ hơn số dư tối thiểu")
			}
		}

		// Cập nhật số dư
		newBalance := account.Balance.Float64 - transaction.Amount
		if err := tp.updateAccountBalance(transaction.AccountID, newBalance); err != nil {
			// Ghi giao dịch thất bại
			transaction.State = "failed"
			transaction.Description += " - Thất bại: " + err.Error()
			tp.transactionRepo.Create(transaction)
			return fmt.Errorf("không thể cập nhật số dư: %w", err)
		}
	}

	// Ghi giao dịch thành công
	transaction.State = "success"
	transaction.Description += " - Thu phí dịch vụ thành công"
	return tp.transactionRepo.Create(transaction)
}

// updateAccountBalance cập nhật số dư tài khoản
func (tp *TransactionProcessor) updateAccountBalance(accountID string, newBalance float64) error {
	// Sử dụng accountRepo để cập nhật balance
	// Cần thêm method UpdateBalance vào AccountRepository interface
	return tp.accountRepo.UpdateBalance(accountID, newBalance)
}
