package database

import (
	"gin-eth-indexer/internal/model"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgresDB(connStr string) (*gorm.DB, error) {
	dsn := connStr
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&model.Transaction{})
	if err != nil {
		log.Err(err).Msg("failed to migrate database")
		return nil, err
	}

	return db, nil
}
