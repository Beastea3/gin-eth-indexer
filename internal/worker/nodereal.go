package worker

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"

	"gin-eth-indexer/internal/model"
	"gin-eth-indexer/internal/repo"
	"gin-eth-indexer/pkg/logger"
)

type NodeRealWorker struct {
	nodeRealWsUrl string
	wsClient      *ethclient.Client
	chainId       *big.Int
	repo          repo.TransactionRepo
}

func NewNodeRealWorker(wsUrl string, chainId *big.Int, db *gorm.DB) (*NodeRealWorker, error) {
	logger.Init(true)
	wsClient, err := ethclient.Dial(wsUrl)
	if err != nil {
		log.Error().Msg("failed to start the ws client")
		return nil, err
	}

	return &NodeRealWorker{
		wsClient: wsClient,
		chainId:  chainId,
		repo:     repo.NewTransactionRepo(db),
	}, nil
}

func (n *NodeRealWorker) processBlock(ctx context.Context, blockNumber *big.Int) {
	block, err := n.wsClient.BlockByNumber(ctx, blockNumber)
	if err != nil {
		log.Err(err).Uint64("blockNum", blockNumber.Uint64()).Msg("failed to fetch block Details")
		return
	}

	log.Info().Uint64("blockNum", blockNumber.Uint64()).Int("txCount", len(block.Transactions())).Msg("Started Processing block")
	txs := make([]model.Transaction, 0)
	for _, tx := range block.Transactions() {
		log.Debug().Str("txHash", tx.Hash().Hex()).Msg("Processing transaction")
		if tx.To() == nil {
			log.Debug().Str("txHash", tx.Hash().Hex()).Msg("Contract creation transaction detected")
			// For future Implementation: Check contract is token, Defi or any contract should pay attention
			// Save to DB for further analysis
		} else if len(tx.Data()) == 0 {
			// Simple ETH Transfer
			log.Debug().Str("txHash", tx.Hash().Hex()).Msg("Simple ETH Transfer detected")
			// Should save to DB for further analysis
			signer := types.LatestSignerForChainID(n.chainId)
			sender, err := types.Sender(signer, tx)
			if err != nil {
				log.Err(err).Str("txHash", tx.Hash().Hex()).Msg("failed to get sender address")
				continue
			}
			transaction := model.Transaction{
				Hash:        tx.Hash().Hex(),
				From:        sender.Hex(), // For future Implementation: Fetch 'from' address
				To:          tx.To().Hex(),
				Value:       tx.Value().String(),
				BlockNumber: block.NumberU64(),
				TimeStamp:   time.Unix(int64(block.Time()), 0),
			}
			txs = append(txs, transaction)
		} else {
			// Contract Interaction
			log.Debug().Str("txHash", tx.Hash().Hex()).Msg("Contract interaction transaction detected")
			// For future Implementation: Decode input data, Identify token transfers, contract calls etc.
			// Save to DB for further analysis
		}
	}
	if err := n.repo.CreateBulk(txs); err != nil {
		log.Err(err).Msg("failed to create bulk transactions")
	}
	log.Info().Uint64("blockNum", blockNumber.Uint64()).Msg("Completed Processing block")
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
			log.Info().Msg("Context done, stopping NodeReal worker")
			n.wsClient.Close()
			return nil
		case err := <-sub.Err():
			log.Err(err).Msg("Subscription Error")
			sub.Unsubscribe()
			newSub, err := n.reconnect(ctx, headers)
			if err != nil {
				log.Err(err).Msg("Failed to reconnect")
				return err
			}
			sub = newSub
		case header := <-headers:
			log.Debug().Uint64("block", header.Number.Uint64()).Msg("Received new block header")
			go n.processBlock(ctx, header.Number)
		}
	}
}

func (n *NodeRealWorker) reconnect(ctx context.Context, headers chan *types.Header) (ethereum.Subscription, error) {
	const maxRetries = 5
	backOffDuration := 5 * time.Second

	for attempt := 0; attempt < maxRetries; attempt++ {
		log.Info().Int("attempt", attempt+1).Int("maxRetries", maxRetries).Dur("backOffDuration", backOffDuration).Msg("Reconnecting after backoff")
		select {
		case <-time.After(backOffDuration):
			log.Info().Msg("Attempting to reconnect to NodeReal WebSocket")
			sub, err := n.wsClient.SubscribeNewHead(ctx, headers)
			if err != nil {
				log.Err(err).Int("attempt", attempt+1).Msg("Reconnection failed")
				backOffDuration *= 2 // Exponential backoff
				continue
			}
			log.Info().Msg("Reconnected to NodeReal")
			return sub, nil
		case <-ctx.Done():
			log.Info().Msg("Context done during reconnection, stopping NodeReal worker")
			n.wsClient.Close()
			return nil, ctx.Err()
		}
	}
	return nil, fmt.Errorf("failed to reconnect after %d attempts", maxRetries)
}
