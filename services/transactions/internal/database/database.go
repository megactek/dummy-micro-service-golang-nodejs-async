package database

import (
	"sync"
	"transaction-service/internal/models"
)

type InMemoryDB struct {
	transactions map[string]models.Transaction
	mutex        sync.RWMutex
}

func NewInMemoryDB() *InMemoryDB {
	return &InMemoryDB{
		transactions: make(map[string]models.Transaction),
	}
}

func (db *InMemoryDB) CreateTransaction(transaction models.Transaction) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	db.transactions[transaction.ID] = transaction
	return nil
}

func (db *InMemoryDB) GetTransaction(id string) (models.Transaction, bool) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	transaction, exists := db.transactions[id]
	return transaction, exists
}

func (db *InMemoryDB) GetTransactionsByUser(userID string) []models.Transaction {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	var userTransactions []models.Transaction
	for _, transaction := range db.transactions {
		if transaction.UserID == userID {
			userTransactions = append(userTransactions, transaction)
		}
	}

	return userTransactions
}

func (db *InMemoryDB) UpdateTransaction(id string, updates models.Transaction) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	if _, exists := db.transactions[id]; !exists {
		return ErrTransactionNotFound
	}

	db.transactions[id] = updates
	return nil
}
