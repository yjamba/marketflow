# MarketFlow - Hexagonal Architecture Documentation

## Overview

MarketFlow implements a **proper hexagonal architecture** (also known as Ports and Adapters) to ensure clean separation of concerns, maintainability, and testability.

## Architecture Principles

### Core Concepts

1. **Domain Layer** - Contains pure business logic, isolated from external concerns
2. **Application Layer** - Orchestrates use cases by coordinating domain services and ports
3. **Infrastructure Layer** - Handles all external interactions (HTTP, databases, caches, etc.)
4. **Ports** - Define contracts between layers using interfaces
5. **Adapters** - Implement ports to integrate with external systems

## Layer Responsibilities

### 1. Domain Layer (`internal/core/`)

**Purpose**: Pure business logic independent of frameworks, databases, or external systems.

#### Components:

- **`model/`** - Domain entities
  - `PriceUpdate`: Represents a single price data point
  - `AggregatedPrice`: Represents calculated price statistics
  - `ExchangeStatus`: Exchange connection state
  - `SystemStatus`: Overall system health

- **`service/`** - Business rules and calculations
  - `PriceCalculator`: Core pricing logic
    - `CalculateAggregatedPrice()`: Computes average, min, max from price data
    - `FindHighestPrice()`: Identifies highest price
    - `FindLowestPrice()`: Identifies lowest price

**Rules**:
- ❌ NO dependencies on infrastructure (no database, HTTP, etc.)
- ❌ NO framework dependencies
- ✅ Pure Go business logic
- ✅ Framework-agnostic
- ✅ Highly testable with unit tests

### 2. Application Layer (`internal/app/`)

**Purpose**: Orchestrate workflows by coordinating domain services and external systems via ports.

#### Components:

- **`port/input/`** - Driving/Primary ports (interfaces that drive the application)
  - `MarketDataUseCaseInputPort`: Defines all use case operations
  
- **`port/output/`** - Driven/Secondary ports (interfaces the application needs)
  - `StorageOutputPort`: Database persistence interface
  - `CacheOutputPort`: Caching interface
  - `MarketDataSourceOutputPort`: External data source interface
  - `DataGeneratorOutputPort`: Test data generation interface

- **`usecase/`** - Application workflows
  - `MarketDataUseCase`: Main orchestrator
  - Individual use case methods (GetAveragePrice, GetHighestPrice, etc.)
  - Concurrency patterns (WorkerPool, FanIn, FanOut)

**Rules**:
- ❌ NO business logic calculations (delegates to domain services)
- ✅ Orchestrates domain services
- ✅ Coordinates between ports
- ✅ Manages transactions and workflows
- ✅ Depends on port interfaces, NOT concrete implementations

**Example**:
```go
// CORRECT: Use case orchestrates, domain service calculates
func (m *MarketDataUseCase) GetAveragePrice(ctx context.Context, symbol string) (*model.AggregatedPrice, error) {
    // 1. Fetch data via output port
    prices, err := m.cache.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
    if err != nil {
        return nil, err
    }
    
    // 2. Delegate calculation to domain service
    return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, "")
}
```

### 3. Infrastructure Layer (`internal/infrastructure/adapter/`)

**Purpose**: Implement ports to integrate with external systems and frameworks.

#### Input Adapters (Driving):

- **`input/http/`** - HTTP REST API adapter
  - `MarketDataHTTPAdapter`: Translates HTTP requests to use case calls
  - Handles request/response serialization
  - HTTP-specific concerns (routing, status codes, headers)

#### Output Adapters (Driven):

- **`output/postgres/`** - PostgreSQL implementation of `StorageOutputPort`
- **`output/redis/`** - Redis implementation of `CacheOutputPort`
- **`output/exchange/`** - Live exchange data implementation of `MarketDataSourceOutputPort`
- **`output/generator/`** - Test data implementation of `DataGeneratorOutputPort`

**Rules**:
- ✅ Implements port interfaces
- ✅ Contains framework-specific code
- ✅ Handles external system details
- ❌ NO business logic
- ✅ Translates between external formats and domain models

## Dependency Flow

```
┌─────────────────────────────────────────────────────────┐
│                    External World                        │
│  (HTTP Clients, Databases, Caches, External Services)   │
└─────────────────────────────────────────────────────────┘
                           │
                           ↓
┌─────────────────────────────────────────────────────────┐
│             Infrastructure Layer (Adapters)              │
│  • HTTP Handlers  • PostgreSQL  • Redis  • Exchange     │
│                                                          │
│         Implements ↓           ↑ Depends on             │
└─────────────────────────────────────────────────────────┘
                           │
                           ↓
┌─────────────────────────────────────────────────────────┐
│              Application Layer (Ports & Use Cases)       │
│  • Input Ports (interfaces)                             │
│  • Output Ports (interfaces)                            │
│  • Use Cases (orchestration)                            │
│                                                          │
│         Depends on ↓                                    │
└─────────────────────────────────────────────────────────┘
                           │
                           ↓
┌─────────────────────────────────────────────────────────┐
│               Domain Layer (Core Business)               │
│  • Entities (Models)                                    │
│  • Domain Services (Business Logic)                     │
│                                                          │
│         NO EXTERNAL DEPENDENCIES                        │
└─────────────────────────────────────────────────────────┘
```

**Key Point**: Dependencies point INWARD. The domain has no dependencies. Infrastructure depends on everything.

## Benefits of This Architecture

1. **Testability**
   - Domain logic can be unit tested without databases or HTTP
   - Use cases can be tested with mock ports
   - Adapters can be integration tested independently

2. **Flexibility**
   - Easy to swap implementations (e.g., PostgreSQL → MongoDB)
   - Add new adapters (e.g., gRPC alongside HTTP) without changing core
   - Run in different modes (live vs. test data)

3. **Maintainability**
   - Clear separation of concerns
   - Each layer has single responsibility
   - Business logic is centralized in domain services

4. **Independence**
   - Business logic independent of frameworks
   - Can change infrastructure without touching business rules
   - Domain models are framework-agnostic

## Common Pitfalls (Now Avoided)

❌ **Before Refactoring**:
```go
// BAD: Business logic in use case
func (m *MarketDataUseCase) GetAveragePrice(...) {
    var sum float64
    for _, p := range prices {
        sum += p.Price  // Calculation in wrong layer!
    }
    avg := sum / float64(len(prices))
}
```

✅ **After Refactoring**:
```go
// GOOD: Use case orchestrates, domain service calculates
func (m *MarketDataUseCase) GetAveragePrice(...) {
    prices, err := m.cache.GetPricesForPeriod(...)
    return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, "")
}
```

## Testing Strategy

### Unit Tests (Domain Layer)
Test pure business logic in isolation:
```go
func TestPriceCalculator_CalculateAggregatedPrice(t *testing.T) {
    calc := service.NewPriceCalculator()
    prices := []*model.PriceUpdate{
        {Price: 100}, {Price: 200}, {Price: 150},
    }
    result, err := calc.CalculateAggregatedPrice(prices, "BTC", "")
    assert.NoError(t, err)
    assert.Equal(t, 150.0, result.AveragePrice)
    assert.Equal(t, 100.0, result.MinPrice)
    assert.Equal(t, 200.0, result.MaxPrice)
}
```

### Integration Tests (Use Cases)
Test orchestration with mock ports:
```go
func TestMarketDataUseCase_GetAveragePrice(t *testing.T) {
    mockCache := &MockCachePort{}
    useCase := NewMarketDataUseCase(nil, mockCache, ...)
    // Test workflow coordination
}
```

### Adapter Tests
Test external integrations:
```go
func TestPostgresRepository_SavePriceUpdate(t *testing.T) {
    // Test database interactions
}
```

## Conclusion

MarketFlow now follows hexagonal architecture principles correctly:
- ✅ Business logic isolated in domain services
- ✅ Use cases orchestrate, not calculate
- ✅ Clear port definitions
- ✅ Proper adapter separation
- ✅ Dependency rule enforced (inward dependencies)
