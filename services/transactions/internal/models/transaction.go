package models

import (
	"time"
)

type Transaction struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`   // "credit" or "debit"
	Status      string    `json:"status"` // "pending", "completed", "failed"
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Type        string  `json:"type" binding:"required,oneof=credit debit"`
	Description string  `json:"description" binding:"required"`
}

type UpdateTransactionStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending completed failed"`
}

type TransactionResponse struct {
	Success bool        `json:"success"`
	Data    Transaction `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type TransactionsResponse struct {
	Success bool          `json:"success"`
	Data    []Transaction `json:"data,omitempty"`
	Error   string        `json:"error,omitempty"`
}
