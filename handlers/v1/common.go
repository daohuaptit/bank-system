package v1

import (
	"time"
)

// parseDate - Parse date string to time.Time
// func parseDate(dateStr string) time.Time {
// 	if dateStr == "" {
// 		return time.Time{}
// 	}

// 	parsed, err := time.Parse("2006-01-02", dateStr)
// 	if err != nil {
// 		return time.Time{}
// 	}

// 	return parsed
// }

// getCurrentDate - Get current date in Vietnamese format
func getCurrentDate() string {
	return time.Now().Format("2/1/2006")
}
