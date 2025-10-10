# MarketFlow

MarketFlow is a system designed to process market data in real-time and offer a RESTful API for accessing price updates and statistics. The application follows a hexagonal architecture for clean separation of concerns and improved maintainability.

## Project Structure

The project follows a hexagonal architecture pattern with clear separation of concerns:

```
marketflow/
├── cmd/                     # Application entry points
│   ├── api/                 # Main API server entry point
│   └── generator/           # Test data generator entry point
├── config/                  # Configuration files and definitions
│   ├── config.go            # Configuration structures and loading
│   └── config.json          # Configuration file
└── internal/                # Private application code
   ├── app/                 # Application layer
   │   ├── port/            # Port definitions (interfaces)
   │   │   ├── input/       # Input port interfaces (driving ports)
   │   │   └── output/      # Output port interfaces (driven ports)
   │   └── usecase/         # Use case implementations (orchestration)
   ├── core/                # Domain layer (business logic)
   │   ├── model/           # Domain models and entities
   │   └── service/         # Domain services (business rules)
   └── infrastructure/      # Infrastructure layer
       ├── adapter/         # Adapters implementation
       │   ├── input/       # Input adapters (driving the application)
       │   │   └── http/    # HTTP/REST adapters
       │   └── output/      # Output adapters (driven by the application)
       │       ├── exchange/   # Exchange data source adapter
       │       ├── generator/  # Test data generator adapter
       │       ├── postgres/   # PostgreSQL repository adapter
       │       └── redis/      # Redis cache adapter
       └── concurrency/     # Concurrency patterns and utilities
           ├── worker_pool.go  # Worker pool implementation
           ├── fan_in.go       # Fan-in pattern
           └── fan_out.go      # Fan-out pattern
```

### Architecture Layers Breakdown

#### Domain Layer (`internal/core/`)
- **Purpose**: Contains the core business logic and entities independent of external concerns
- **model/**: Domain entities representing the core business concepts
  - Market data structures, price models, exchange models
  - Business rules and validations
- **service/**: Domain-specific logic and business rules
  - PriceCalculator: Pure business logic for price calculations
  - Market service interfaces and business operations
  - Free from external dependencies (no database, HTTP, etc.)

#### Application Layer (`internal/app/`)
- **Purpose**: Orchestrates the flow of data between the domain and adapters
- **port/**: Defines interfaces for communication between layers
  - **input/**: Inbound interfaces used by primary/driving adapters to call the application
  - **output/**: Outbound interfaces implemented by secondary/driven adapters
- **usecase/**: Implements application use cases
  - Coordinates between domain services and ports
  - Implements business workflows and transactions
  - Uses infrastructure utilities (worker pools, fan-in/out) for concurrent processing
  - **Does NOT contain business logic** (delegates to domain services)

#### Infrastructure Layer (`internal/infrastructure/`)
- **Purpose**: Provides technical utilities and external system integrations
- **adapter/**: Converts between the application's interface and external systems
  - **Input Adapters** (`adapter/input/http/`):
    - HTTP controllers, REST API endpoints
    - Request/response handling and validation
    - Translates HTTP requests to use case calls
  - **Output Adapters** (`adapter/output/`):
    - **postgres/**: PostgreSQL data persistence implementation
    - **redis/**: Redis caching implementation
    - **exchange/**: Live exchange data source implementation
    - **generator/**: Test data generation implementation
- **concurrency/**: Reusable concurrency patterns
  - **WorkerPool**: Manages parallel processing with worker goroutines
  - **FanIn**: Aggregates multiple channels into one
  - **FanOut**: Distributes work from one channel to many workers

#### Entry Points (`cmd/`)
- **Purpose**: Application bootstrap and configuration
- **api/**: Main API server executable
- **generator/**: Test data generator executable

#### Configuration (`config/`)
- **Purpose**: Application configuration management
- Configuration structures, loading, and default values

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

1. **Fan-in**: Aggregating multiple market data streams into a single channel for centralized processing
   - Located in: `internal/app/usecase/market_data_usecase.go` (FanIn struct)
   - Purpose: Combines data from multiple exchanges into a single processing pipeline

2. **Fan-out**: Distributing incoming data updates to multiple workers
   - Located in: `internal/app/usecase/market_data_usecase.go` (FanOut struct)
   - Purpose: Spreads processing load across multiple workers for parallel execution

3. **Worker Pool**: Managing a set of workers for processing live updates
   - Located in: `internal/app/usecase/market_data_usecase.go` (WorkerPool struct)
   - Purpose: Efficiently processes data with a fixed number of workers to prevent resource exhaustion

4. **Generator**: Producing synthetic market data for Test Mode
   - Located in: `internal/infrastructure/adapter/output/generator/data_generator.go`
   - Purpose: Creates realistic market data for testing without requiring external exchanges

5. **Batching**: Collecting updates for efficient database writes
   - Located in: `internal/infrastructure/adapter/output/postgres/repository.go`
   - Purpose: Improves performance by reducing database write operations through batching

These patterns work together to ensure efficient data processing, fault tolerance, and scalability within the application.