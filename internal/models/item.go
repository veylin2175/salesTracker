package models

import (
	"time"
)

type Item struct {
	ID          int64     `json:"id" db:"id"`
	Amount      float64   `json:"amount" db:"amount" validate:"required,min=0"`
	Date        time.Time `json:"date" db:"date" validate:"required"`
	Category    string    `json:"category" db:"category" validate:"required,max=100"`
	Description string    `json:"description,omitempty" db:"description"`
}
