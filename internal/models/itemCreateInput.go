package models

type ItemCreateInput struct {
	Amount      float64 `json:"amount" validate:"required,min=0"`
	Date        string  `json:"date" validate:"required"` // Принимаем как строку, потом парсим
	Category    string  `json:"category" validate:"required,max=100"`
	Description string  `json:"description,omitempty"`
}
