package services

import (
	"log"
	"time"
	"transaction-service/internal/database"
	"transaction-service/internal/models"

	"github.com/google/uuid"
)

type TransactionService struct {
	db *database.InMemoryDB
}

func NewTransactionService(db *database.InMemoryDB) *TransactionService {
	return &TransactionService{
		db: db,
	}
}

func (s *TransactionService) CreateTransaction(userID string, req models.CreateTransactionRequest) (models.Transaction, error) {
	transaction := models.Transaction{
		ID:          uuid.New().String(),
		UserID:      userID,
		Amount:      req.Amount,
		Type:        req.Type,
		Status:      "pending",
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.CreateTransaction(transaction); err != nil {
		return models.Transaction{}, err
	}

	log.Printf("Transaction created: %s for user %s", transaction.ID, userID)
	return transaction, nil
}

func (s *TransactionService) GetTransaction(id string) (models.Transaction, error) {
	transaction, exists := s.db.GetTransaction(id)
	if !exists {
		return models.Transaction{}, database.ErrTransactionNotFound
	}
	return transaction, nil
}

func (s *TransactionService) GetTransactionsByUser(userID string) []models.Transaction {
	return s.db.GetTransactionsByUser(userID)
}

func (s *TransactionService) UpdateTransactionStatus(id string, status string) (models.Transaction, error) {
	transaction, exists := s.db.GetTransaction(id)
	if !exists {
		return models.Transaction{}, database.ErrTransactionNotFound
	}

	transaction.Status = status
	transaction.UpdatedAt = time.Now()

	if err := s.db.UpdateTransaction(id, transaction); err != nil {
		return models.Transaction{}, err
	}

	log.Printf("Transaction status updated: %s -> %s", id, status)
	return transaction, nil
}
