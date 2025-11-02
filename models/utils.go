package models

import (
	"database/sql"
)

// NullStringFrom creates a sql.NullString from a string
func NullStringFrom(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// NullFloat64FromPtr creates a sql.NullFloat64 from a float64 pointer
func NullFloat64FromPtr(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: *f, Valid: true}
}

// NullFloat64From creates a sql.NullFloat64 from a float64
func NullFloat64From(f float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: f, Valid: true}
}

// NullIntFromPtr creates a sql.NullInt64 from an int pointer
func NullIntFromPtr(i *int) sql.NullInt64 {
	if i == nil {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(*i), Valid: true}
}

// NullIntFrom creates a sql.NullInt64 from an int
func NullIntFrom(i int) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(i), Valid: true}
}
