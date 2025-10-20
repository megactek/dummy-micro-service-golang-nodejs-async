package handlers

import (
	"net/http"
	"transaction-service/internal/models"
	"transaction-service/internal/services"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
	messageService     *services.MessageService
}

func NewTransactionHandler(transactionService *services.TransactionService, messageService *services.MessageService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		messageService:     messageService,
	}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req models.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TransactionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	userID := c.GetString("userID")
	transaction, err := h.transactionService.CreateTransaction(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.TransactionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Publish event
	h.messageService.PublishTransactionEvent("transaction.created", transaction)

	c.JSON(http.StatusCreated, models.TransactionResponse{
		Success: true,
		Data:    transaction,
	})
}

func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	userID := c.GetString("userID")
	transactions := h.transactionService.GetTransactionsByUser(userID)

	c.JSON(http.StatusOK, models.TransactionsResponse{
		Success: true,
		Data:    transactions,
	})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	id := c.Param("id")
	transaction, err := h.transactionService.GetTransaction(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.TransactionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.TransactionResponse{
		Success: true,
		Data:    transaction,
	})
}

func (h *TransactionHandler) UpdateTransactionStatus(c *gin.Context) {
	id := c.Param("id")
	var req models.UpdateTransactionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TransactionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	transaction, err := h.transactionService.UpdateTransactionStatus(id, req.Status)
	if err != nil {
		c.JSON(http.StatusNotFound, models.TransactionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Publish event
	h.messageService.PublishTransactionEvent("transaction.updated", transaction)

	c.JSON(http.StatusOK, models.TransactionResponse{
		Success: true,
		Data:    transaction,
	})
}
