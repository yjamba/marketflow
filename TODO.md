# MarketFlow TO-DO

  - [x] ~~Transfer Fan In/Out and Worker pool from buisness logic to aplication layer~~ (Already in correct layer)

## Architecture Refactoring (Completed Oct 10, 2025)
  - [x] Create domain service layer (internal/core/service/)
  - [x] Extract business logic from use cases to domain services
  - [x] Remove duplicate adapters (internal/adapter/web/)
  - [x] Ensure proper hexagonal architecture compliance
  - [x] Update documentation to reflect architecture changes
  - [x] Verify all layers have single, clear responsibilities

# Jamba's


# Keneke's
  - [x] config.LoadConfig() function in config.go
  - [x] Replacing Gorilla Mux with standard net/http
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

- [ ] **Implement Single Exchange Data Source**
  - [x] Create TCP connection to exchange1 (port 40101)
  - [x] Implement resilient connection handling (warnings instead of crashes)
  - [ ] Implement basic data parsing for price updates
  - [ ] Add connection status monitoring and error handling
  - [ ] Create simple logging for received data
  - [ ] Implement basic reconnection logic
  - [x] Test with Docker container

## Phase 2: Concurrency Pattern Foundation

- [ ] **Study and Design Concurrency Patterns**
  - [ ] Review Fan-in pattern for data aggregation
  - [ ] Design Fan-out pattern for data distribution
  - [ ] Plan Worker Pool implementation for parallel processing
  - [ ] Sketch Generator pattern for test data creation
  - [ ] Document pattern interactions and data flow

- [ ] **Implement Basic Concurrency Structure**
  - [ ] Create Worker Pool foundation
  - [ ] Implement simple Fan-in aggregator
  - [ ] Add basic channel communication between components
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

- [ ] **Core API Endpoints**
  - [ ] Implement API server setup with middleware
  - [ ] Create /prices/latest/{symbol} endpoint
  - [ ] Add /prices/latest/{exchange}/{symbol} endpoint
  - [ ] Implement /health endpoint
  - [ ] Create /mode/test and /mode/live endpoints
  - [ ] Add API input validation
  - [ ] Test API with single exchange data

## Phase 6: Multiple Data Sources

- [ ] **Add Remaining Exchange Sources**
  - [ ] Implement exchange2 source (port 40102)
  - [ ] Implement exchange3 source (port 40103)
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

- [ ] **Remaining API Endpoints**
  - [ ] Add /prices/highest/{symbol} endpoints
  - [ ] Add /prices/lowest/{symbol} endpoints
  - [ ] Add /prices/average/{symbol} endpoints
  - [ ] Implement period parameter for time range queries
  - [ ] Add pagination for large result sets
  - [ ] Create API documentation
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

- [ ] **Technical Documentation**
  - [ ] Architecture diagram
  - [ ] Concurrency pattern explanations
  - [ ] Data flow documentation

- [ ] **User Documentation**
  - [ ] API documentation
  - [ ] Configuration guide
  - [ ] Deployment instructions
  - [ ] Troubleshooting guide