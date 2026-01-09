package main

import (
	"context"
	"math/big"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"

	"gin-eth-indexer/internal/database"
	"gin-eth-indexer/internal/handler"
	"gin-eth-indexer/internal/worker"
	"gin-eth-indexer/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Info().Msg("env file not found, reading envs from system")
	}

	wsUrl := os.Getenv("NODEREAL_WS_ENDPOINT")
	if wsUrl == "" {
		log.Fatal().Msg("WS_URL not found")
	}

	dbConnStr := os.Getenv("DB_CONN_STR")
	if dbConnStr == "" {
		log.Fatal().Msg("DB_CONN_STR not found")
	}

	router := gin.Default()
	logger.Init(false)
	db, err := database.InitPostgresDB(dbConnStr)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize database")
	}

	indexerWorker, err := worker.NewNodeRealWorker(wsUrl, big.NewInt(1), db)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create indexer worker")
	}
	ctx := context.Background()
	go indexerWorker.Start(ctx)

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	txHandler := handler.NewTransactionHandler(db)
	txApi := router.Group("/api/tx")

	{
		txApi.GET("/:hash", txHandler.GetTransactionByHash)
		txApi.GET("/latest100", txHandler.ListLatest100)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	router.Run(":" + port)
}
