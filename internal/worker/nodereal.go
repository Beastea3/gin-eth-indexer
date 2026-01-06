package worker

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog/log"

	"gin-eth-indexer/pkg/logger"
)

type NodeRealWorker struct {
	nodeRealWsUrl string
	wsClient      *ethclient.Client
	chainId       *big.Int
}

func NewNodeRealWorker(wsUrl string) (*NodeRealWorker, error) {
	logger.Init(true)
	wsClient, err := ethclient.Dial(wsUrl)
	if err != nil {
		log.Error().Msg("failed to start the ws client")
		return nil, err
	}

	return &NodeRealWorker{
		wsClient: wsClient,
	}, nil
}

func (n *NodeRealWorker) processBlock(ctx context.Context, blockNumber *big.Int) {
	block, err := n.wsClient.BlockByNumber(ctx, blockNumber)
	if err != nil {
		log.Err(err).Uint64("blockNum", blockNumber.Uint64()).Msg("failed to fetch block Details")
		return
	}

	log.Info().Uint64("blockNum", blockNumber.Uint64()).Int("txCount", len(block.Transactions())).Msg("Started Processing block")
}

func (n *NodeRealWorker) Start(ctx context.Context) error {
	log.Info().Msg("NodeReal worker is starting")

	headers := make(chan *types.Header)
	sub, err := n.wsClient.SubscribeNewHead(ctx, headers)

	if err != nil {
		log.Err(err).Msg("failed to subscrive the new head")
		return err
	}

	defer sub.Unsubscribe()

	log.Info().Msg("Subscribed to header successfully")

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-sub.Err():
			log.Err(err).Msg("Subscription Error")
			return err
		case header := <-headers:
			log.Debug().Uint64("block", header.Number.Uint64()).Msg("Received new block header")
			go n.processBlock(ctx, header.Number)
		}
	}
}

func (n *NodeRealWorker) Close(ctx context.Context) {
	if n.wsClient == nil {
		return
	}
	n.wsClient.Close()

}
