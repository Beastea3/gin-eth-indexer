package handler

import (
	"gin-eth-indexer/internal/repo"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TransactionHandler struct {
	repo repo.TransactionRepo
}

func NewTransactionHandler(db *gorm.DB) *TransactionHandler {
	return &TransactionHandler{repo: repo.NewTransactionRepo(db)}
}

func (h *TransactionHandler) GetTransactionByHash(c *gin.Context) {
	const hashParam = "hash"
	hash := c.Param(hashParam)
	tx, err := h.repo.GetByHash(hash)
	if err != nil {
		c.JSON(404, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(200, Success(tx))

}

func (h *TransactionHandler) ListLatest100(c *gin.Context) {
	txs, err := h.repo.ListLatestN(100)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch transactions"})
		return
	}

	c.JSON(200, Success(txs))
}
