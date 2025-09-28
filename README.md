# MarketFlow

MarketFlow is a system designed to process market data in real-time and offer a RESTful API for accessing price updates and statistics. The application follows a hexagonal architecture for clean separation of concerns and improved maintainability.

## Architecture

The project is structured following hexagonal architecture principles:

### Domain Layer
- Core business entities and logic (`internal/domain/model`)
- Domain services (`internal/domain/service`)

### Application Layer
- Use cases that implement business logic (`internal/app/usecase`)
- Port interfaces (`internal/app/port`)

### Infrastructure Layer
- Adapters for external interactions:
  - Input adapters: HTTP server (`internal/infrastructure/adapter/input/http`)
  - Output adapters: 
    - PostgreSQL repository (`internal/infrastructure/adapter/output/postgres`)
    - Redis cache (`internal/infrastructure/adapter/output/redis`)
    - Exchange data source (`internal/infrastructure/adapter/output/exchange`)
    - Test data generator (`internal/infrastructure/adapter/output/testgen`)

### Utility Packages
- Concurrency patterns (`pkg/concurrency`)
- Logging (`pkg/logger`)
- Configuration (`pkg/config`)

## Operation Modes

MarketFlow supports two operational modes:

1. **Live Mode**: Fetches real-time price data from external exchange services
2. **Test Mode**: Generates synthetic market data locally

## Prerequisites

- Go 1.21+
- PostgreSQL
- Redis
- Docker (for running exchange emulators)

## Configuration

Configuration is managed via YAML files in the `config` directory:

- `config.yaml`: Main application configuration
- `testgen_config.yaml`: Test data generator configuration

## Exchange Emulators

To run the exchange emulators:

1. Define your CPU architecture:
```bash
# For AMD64
docker load -i exchange1_amd64.tar
docker load -i exchange2_amd64.tar
docker load -i exchange3_amd64.tar

# For ARM64
docker load -i exchange1_arm64.tar
docker load -i exchange2_arm64.tar
docker load -i exchange3_arm64.tar
```

2. Run the containers:
```bash
docker run -p 40101:40101 --name exchange1 -d exchange1-amd64  # or exchange1-arm64
docker run -p 40102:40102 --name exchange2 -d exchange2-amd64  # or exchange2-arm64
docker run -p 40103:40103 --name exchange3 -d exchange3-amd64  # or exchange3-arm64
```

## Running the Application

1. Start the main API service:
```bash
go run cmd/api/main.go
```

2. If needed, start the test data generator:
```bash
go run cmd/testgenerator/main.go
```

## API Endpoints

### Market Data API

- `GET /prices/latest/{symbol}`: Get the latest price for a given symbol
- `GET /prices/latest/{exchange}/{symbol}`: Get the latest price from a specific exchange
- `GET /prices/highest/{symbol}`: Get the highest price over a period
- `GET /prices/highest/{exchange}/{symbol}`: Get the highest price from a specific exchange
- `GET /prices/highest/{symbol}?period={duration}`: Get the highest price within a specified duration
- `GET /prices/lowest/{symbol}`: Get the lowest price over a period
- `GET /prices/lowest/{exchange}/{symbol}`: Get the lowest price from a specific exchange
- `GET /prices/lowest/{symbol}?period={duration}`: Get the lowest price within a specified duration
- `GET /prices/average/{symbol}`: Get the average price over a period
- `GET /prices/average/{exchange}/{symbol}`: Get the average price from a specific exchange
- `GET /prices/average/{symbol}?period={duration}`: Get the average price within a specified duration

### Data Mode API

- `POST /mode/test`: Switch to Test Mode (use generated data)
- `POST /mode/live`: Switch to Live Mode (fetch data from provided programs)

### System Health

- `GET /health`: Get system status information

## Concurrency Patterns

The application implements the following concurrency patterns:

1. **Fan-in**: Aggregating multiple market data streams into a single channel
2. **Fan-out**: Distributing incoming data updates to multiple workers
3. **Worker Pool**: Managing a set of workers for processing live updates
4. **Generator**: Producing synthetic market data for Test Mode
5. **Batching**: Collecting updates for efficient database writes