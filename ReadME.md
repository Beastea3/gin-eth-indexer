# Gin Eth Indexer

## Features

### Core Functionality
- **Real-time Block Indexing**: Subscribe to NodeReal WebSocket API to receive new block events
- **Transaction Processing**: Extract and analyze Ethereum transactions from blocks
  - Simple ETH transfers
  - Contract interactions (Furture Implementation)
  - Contract creation transactions (Furture Implementation)
- **Persistent Storage**: Store transaction data in PostgreSQL with indexed queries for fast retrieval
- **Robust WebSocket Handling**: 
  - Automatic reconnection with exponential backoff on connection loss
  - Maximum retry limit to prevent infinite loops
  - Graceful shutdown and context-aware cleanup

### REST API
- `GET /api/tx/:has` - Get transaction by hash
- `GET /api/tx/latest100` - Get the latest 100 transactions from the database

## Project Structure

```
gin-eth-indexer/
├── cmd/
│   ├── api/          # API server entry point
│   └── indexer/      # Indexer worker entry point
├── internal/
│   ├── database/     # Database initialization and connection management
│   ├── handler/      # HTTP request handlers
│   ├── model/        # Data models (Transaction)
│   ├── repo/         # Data access layer / repositories
│   └── worker/       # Blockchain indexing worker
└── pkg/
    └── logger/       # Logging utilities
```

## Installation Using Docker Compose (Recommended)

```bash
docker compose --env-file .env up -d
```

This will start two services:
- PostgreSQL database service
- Go indexer API service

## Configuration

Create a `.env` file in the project root with the following variables:

```env
# Database Configuration
DATABASE_URL=host=localhost user=postgres password=indexer666 dbname=indexer port=5432 sslmode=disable

# NodeReal WebSocket Endpoint
NODEREAL_WS_ENDPOINT=wss://ethereum-mainnet.nodereal.io/ws/v1/<YOUR_API_KEY>

#Database Password (useful when deployed by docker compose)
POSTGRES_PASSWORD="indexer666"
```

## Usage

### Running the API Server

```bash
go run main.go
```

The server will start on `http://localhost:3003`

## Known Limitations

- **No Backfilling**: When the service is down, blocks generated during the downtime are ignored. There is currently no mechanism to backfill missed blocks on restart.
- **Simple Transaction Filtering**: Currently only processes:
  - Simple ETH transfers (no input data)
- **Single Worker**: Currently supports a single indexing worker. Distributed indexing is not implemented.
