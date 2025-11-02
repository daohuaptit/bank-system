package v1

import (
	"fmt"
	"strings"
)

// AllowedTransactionTypes định nghĩa các loại giao dịch được phép cho từng loại tài khoản
var AllowedTransactionTypes = map[string][]string{
	"debit": {
		"deposit",    // nạp tiền
		"withdraw",   // rút tiền
		"transfer",   // chuyển tiền
		"fee-charge", // phí dịch vụ
	},
	"saving": {
		"deposit",    // nạp tiền
		"withdraw",   // rút tiền
		"transfer",   // chuyển tiền
		"fee-charge", // phí dịch vụ
	},
	"credit": {
		"payment",    // thanh toán
		"fee-charge", // thanh toán dịch vụ
	},
	"loan": {
		"loan",      // vay
		"repayment", // trả nợ
	},
}

// ValidateTransaction kiểm tra xem loại tài khoản có hỗ trợ loại giao dịch không
func ValidateTransaction(accountType, txType string) error {
	allowed := AllowedTransactionTypes[accountType]
	for _, t := range allowed {
		if t == txType {
			return nil
		}
	}
	return fmt.Errorf("tài khoản loại '%s' không hỗ trợ giao dịch '%s'", accountType, txType)
}

// GetAccountTypeFromID lấy loại tài khoản từ AccountID
func GetAccountTypeFromID(accountID string) (string, error) {
	// Format: CN01-DBT-000001, CN01-CRD-000001, etc.
	parts := strings.Split(accountID, "-")
	if len(parts) < 2 {
		return "", fmt.Errorf("định dạng AccountID không hợp lệ: %s", accountID)
	}

	accountTypeCode := strings.ToLower(parts[1])

	// Map từ code sang tên đầy đủ
	switch accountTypeCode {
	case "dbt":
		return "debit", nil
	case "sav":
		return "saving", nil
	case "crd":
		return "credit", nil
	case "loa":
		return "loan", nil
	default:
		return "", fmt.Errorf("loại tài khoản không hợp lệ: %s", accountTypeCode)
	}
}

// TransactionTypeNames mapping từ code sang tên tiếng Việt
var TransactionTypeNames = map[string]string{
	"deposit":    "Nạp tiền",
	"withdraw":   "Rút tiền",
	"transfer":   "Chuyển khoản",
	"payment":    "Thanh toán",
	"loan":       "Vay tiền",
	"repayment":  "Trả nợ",
	"fee-charge": "Phí dịch vụ",
}

// GetTransactionTypeName lấy tên tiếng Việt của loại giao dịch
func GetTransactionTypeName(txType string) string {
	if name, exists := TransactionTypeNames[txType]; exists {
		return name
	}
	return txType
}

// AccountTypeNames mapping từ code sang tên tiếng Việt
var AccountTypeNames = map[string]string{
	"debit":  "Tài khoản ghi nợ",
	"saving": "Tài khoản tiết kiệm",
	"credit": "Tài khoản tín dụng",
	"loan":   "Tài khoản vay",
}

// GetAccountTypeName lấy tên tiếng Việt của loại tài khoản
func GetAccountTypeName(accountType string) string {
	if name, exists := AccountTypeNames[accountType]; exists {
		return name
	}
	return accountType
}
