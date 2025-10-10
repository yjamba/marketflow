# MarketFlow TO-DO

# Jamba's

# Keneke's
  - [x] config.LoadConfig() function in config.go
  - [x] Replacing Gorilla Mux with standard net/http
  - [x] HTTP adapter implementation with standard library routing
  - [x] Manual path parameter extraction using strings.Split()
  - [x] HTTP method validation (GET/POST)
  - [x] Modular HTTP adapter structure (7 focused files)
  - [x] YAML config to standard library solution (JSON)
  - [x] Server initialization
  - [x] Logging setup
  - [x] Basic HTTP server setup in main.go
  - [x] Simple health check endpoint
  - [x] Basic logging setup
  - [x] Create HTTP handler (placeholder for now - will be connected to real handlers later)
  - [x] Fixed Docker build issues (Go version mismatch 1.21 → 1.23)
  - [x] Fixed port conflict (PostgreSQL 5432 → 5433)
  - [x] Made exchange connections resilient (non-blocking startup)
  - [x] Graceful shutdown implementation
  - [x] Docker Compose configuration with health checks
  - [x] Implemented separated port structure (input/output) - Removed legacy ports.go
  - [x] Removed duplicate MarketService - Using Input Ports only
  - [x] Transfer Fan In/Out and Worker pool from buisness logic to aplication layer

## Architecture Refactoring (Completed Oct 10, 2025)
  - [x] Create domain service layer (internal/core/service/)
  - [x] Extract business logic from use cases to domain services
  - [x] Remove duplicate adapters (internal/adapter/web/)
  - [x] Ensure proper hexagonal architecture compliance
  - [x] Update documentation to reflect architecture changes
  - [x] Verify all layers have single, clear responsibilities
  - [x] Refactor HTTP adapter to use standard library only (removed Gorilla Mux)
  - [x] Split monolithic http_adapter.go into focused smaller files:
    - adapter.go (core struct and constructor)
    - routes.go (route registration)
    - routing.go (path parsing logic)
    - handlers_price.go (price endpoint handlers)
    - handlers_system.go (system endpoint handlers)
    - middleware.go (CORS and logging middleware)
    - response.go (response helpers and error types)

## Exchange Issues to Fix:
  - [x] Fix Architecture Mismatch: Have ARM64 images but need x86_64/amd64 images for system
  - [x] Updated docker-compose.yml with correct image names (exchange1:latest, exchange2:latest, exchange3:latest)
  - [x] Fix Network Config: Change 127.0.0.1 to Docker service names (exchange1, exchange2, exchange3)
  - [x] Add environment variables for exchange hosts in docker-compose and main.go
  - [x] Implement channel consumer for price updates (prevents blocking after 100 messages)
  - [x] Implement Disconnect() method for graceful shutdown
  - [x] Implement GetStatus() method for connection monitoring
  - [x] Implement Subscribe() method to return updates channel
  - [x] Implement reconnectWithBackoff() for auto-reconnection

## Phase 1: Core Data Acquisition

- [x] **Implement Single Exchange Data Source**
  - [x] Create TCP connection to exchange1 (port 40101)
  - [x] Implement resilient connection handling (warnings instead of crashes)
  - [x] Implement basic data parsing for price updates (parseUpdate method with JSON parsing)
  - [x] Add connection status monitoring and error handling (GetStatus method)
  - [x] Create simple logging for received data (slog throughout)
  - [x] Implement basic reconnection logic (reconnectWithBackoff with exponential backoff)
  - [x] Test with Docker container

## Phase 2: Concurrency Pattern Foundation

- [x] **Study and Design Concurrency Patterns**
  - [x] Review Fan-in pattern for data aggregation
  - [x] Design Fan-out pattern for data distribution
  - [x] Plan Worker Pool implementation for parallel processing
  - [x] Sketch Generator pattern for test data creation
  - [x] Document pattern interactions and data flow

- [x] **Implement Basic Concurrency Structure**
  - [x] Create Worker Pool foundation (internal/infrastructure/concurrency/worker_pool.go)
  - [x] Implement simple Fan-in aggregator (internal/infrastructure/concurrency/fan_in.go)
  - [x] Add basic channel communication between components
  - [ ] Test concurrency with single exchange source

## Phase 3: Data Caching Implementation

- [x] **Redis Caching Layer** yep
  - [x] Configure Redis connection
  - [x] Define key structure for price data
  - [x] Implement SavePriceUpdate method
  - [x] Implement GetLatestPrice method
  - [x] Add TTL for cached data
  - [x] Implement batch saving mechanism
  - [x] Add error handling and fallback mechanisms
  - [x] Test caching with single exchange source

## Phase 4: Persistent Storage

- [x] **PostgreSQL Data Layer** yep
  - [x] Create database schema for market data
  - [x] Implement repository connection management
  - [x] Create SaveAggregatedPrice method
  - [x] Implement batch inserts for performance
  - [x] Add aggregation queries for price statistics
  - [x] Implement data retention policy (SQL function)
  - [x] Test storage with cached data from single exchange

## Phase 5: Initial API Implementation

- [x] **Core API Endpoints**
  - [x] Implement API server setup with middleware
  - [x] Create /prices/latest/{symbol} endpoint
  - [x] Add /prices/latest/{exchange}/{symbol} endpoint
  - [x] Implement /health endpoint
  - [x] Create /mode/test and /mode/live endpoints
  - [x] Add API input validation
  - [x] Integration with main.go for server startup
  - [x] Wire up PostgreSQL and Redis connections
  - [x] Initialize use case with all dependencies
  - [x] Configure HTTP adapter with use case
  - [x] Environment variable support for Docker deployment
  - [ ] Test API with single exchange data
  - [ ] Implement actual price update processing in consumePriceUpdates()

## Phase 6: Multiple Data Sources

- [ ] **Add Remaining Exchange Sources**
  - [x] Implement exchange2 source (port 40102)
  - [x] Implement exchange3 source (port 40103)
  - [ ] Update Fan-in to handle multiple sources
  - [ ] Add per-exchange metrics and monitoring
  - [ ] Test with all three exchange containers

- [ ] **Test Data Generator**
  - [ ] Implement synthetic data generator
  - [ ] Add configurable volatility and update frequency
  - [ ] Create realistic market movement simulation
  - [ ] Test generator mode independently
  - [ ] Implement mode switching between live and test

## Phase 7: Advanced Concurrency Patterns

- [ ] **Enhanced Concurrency Implementation**
  - [ ] Optimize Worker Pool with load balancing
  - [ ] Improve Fan-out for better work distribution
  - [ ] Add backpressure handling mechanisms
  - [ ] Implement graceful shutdown for all components
  - [ ] Add metrics for concurrency performance
  - [ ] Test system under load

## Phase 8: Complete API Implementation

- [x] **Remaining API Endpoints**
  - [x] Add /prices/highest/{symbol} endpoints
  - [x] Add /prices/lowest/{symbol} endpoints
  - [x] Add /prices/average/{symbol} endpoints
  - [x] Implement period parameter for time range queries
  - [x] Add exchange-specific endpoints for all price types
  - [ ] Test all API endpoints with live and test data

## Phase 9: Final Features

- [ ] **System Robustness**
  - [ ] Implement comprehensive error handling
  - [ ] Add retry mechanisms for external services
  - [ ] Create circuit breakers for dependencies
  - [ ] Enhance logging with structured logs
  - [ ] Add application metrics and monitoring
  - [ ] Implement rate limiting for API

- [ ] **Performance Optimization**
  - [ ] Profile and optimize database queries
  - [ ] Tune Redis caching strategies
  - [ ] Optimize concurrency parameters
  - [ ] Add connection pooling where appropriate
  - [ ] Implement query result caching

- [x] **Deployment Readiness** yep
  - [x] Create Docker container for application
  - [x] Add docker-compose for local development
  - [x] Create environment-specific configurations
  - [x] Add health checks for container orchestration
  - [x] Multi-stage Dockerfile with Alpine Linux
  - [x] Docker networking between services (API, PostgreSQL, Redis)
  - [x] Document deployment process

## Testing Milestones

- [ ] **Unit Tests**
  - [ ] Domain model tests
  - [ ] Use case tests with mocked dependencies
  - [ ] Adapter interface tests

- [ ] **Integration Tests**
  - [ ] Database repository tests
  - [ ] Redis cache tests
  - [ ] Exchange connection tests

- [ ] **System Tests**
  - [ ] Full API endpoint tests
  - [ ] Concurrency and performance tests
  - [ ] Failover and recovery tests

## Documentation Tasks

- [x] **Technical Documentation**
  - [x] Architecture diagram (ARCHITECTURE.md)
  - [x] Concurrency pattern explanations (documented during refactoring)
  - [x] Data flow documentation (included in ARCHITECTURE.md)

- [ ] **User Documentation**
  - [ ] API documentation
  - [ ] Configuration guide
  - [ ] Deployment instructions
  - [ ] Troubleshooting guide