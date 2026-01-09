package repo

import (
	"gin-eth-indexer/internal/model"

	"gorm.io/gorm"
)

type TransactionRepo interface {
	CreateBulk(transactions []model.Transaction) error
	GetByHash(hash string) (*model.Transaction, error)
	ListLatestN(n int) ([]model.Transaction, error)
}

type dbtTansactionRepo struct {
	db *gorm.DB
}

func NewTransactionRepo(db *gorm.DB) TransactionRepo {
	return &dbtTansactionRepo{db: db}
}

func (repo *dbtTansactionRepo) CreateBulk(transactions []model.Transaction) error {
	return repo.db.Create(&transactions).Error
}

func (repo *dbtTansactionRepo) GetByHash(hash string) (*model.Transaction, error) {
	var tx model.Transaction
	result := repo.db.First(&tx, "hash = ?", hash)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tx, nil
}

func (repo *dbtTansactionRepo) ListLatestN(n int) ([]model.Transaction, error) {
	var txs []model.Transaction
	result := repo.db.Order("block_number desc").Limit(n).Find(&txs)
	if result.Error != nil || txs == nil {
		return nil, result.Error
	}
	return txs, nil
}
