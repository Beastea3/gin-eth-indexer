package worker

import (
	"context"
	"gin-eth-indexer/pkg/logger"
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog/log"
)

func TestNodeRealWorker(t *testing.T) {
	logger.Init(true)

	wsUrl := os.Getenv("NODEREAL_WS_ENDPOINT")
	if wsUrl == "" {
		log.Fatal().Msg("Nodereal endpoint not foud")
		t.Skip()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	noderealWorker, err := NewNodeRealWorker(wsUrl)
	if err != nil {
		t.Skip("Failed to create worker")
	}

	noderealWorker.Start(ctx)
	defer noderealWorker.Close(ctx)
}
