package models

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceID   uuid.UUID  `json:"service_id"`
	ServiceName string     `json:"service_name,omitempty"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

var (
	ErrInvalidPrice = errors.New("price must be greater than or equal to 0")
)

func ParseMonth(s string) (time.Time, error) {
	s = strings.TrimSpace(s)

	formats := []string{
		"01-2006",    // MM-YYYY (preferred)
		"2006-01-02", // YYYY-MM-DD
		"02-01-2006", // DD-MM-YYYY
		"2006/01/02", // YYYY/MM/DD
		"02/01/2006", // DD/MM/YYYY
		"01/02/2006", // MM/DD/YYYY
		"01/2006",    // MM/YYYY
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
		}
	}

	return time.Time{}, errors.New("invalid date format, expected MM-YYYY, YYYY-MM-DD, DD-MM-YYYY, or similar")
}

func FormatMonth(t time.Time) string {
	return t.Format("01-2006")
}
