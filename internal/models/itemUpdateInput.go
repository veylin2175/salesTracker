package models

type ItemUpdateInput struct {
	Amount      *float64 `json:"amount,omitempty" validate:"omitempty,min=0"`
	Date        *string  `json:"date,omitempty" validate:"omitempty"`
	Category    *string  `json:"category,omitempty" validate:"omitempty,max=100"`
	Description *string  `json:"description,omitempty"`
}
