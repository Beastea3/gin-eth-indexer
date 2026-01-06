package main

import (
	"gin-eth-indexer/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	logger.Init(false)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	router.Run(":3003")
}
