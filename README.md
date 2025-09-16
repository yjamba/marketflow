# MarketFlow

A Go application structured with Hexagonal Architecture (Ports and Adapters) pattern.

## Project Structure

The project follows hexagonal architecture principles with the following structure:

```
marketflow/
├── cmd/                    # Application entry points
│   └── api/                # API server entry point
├── config/                 # Configuration files
├── internal/               # Private application code
│   ├── adapter/            # Adapters implementation
│   │   ├── primary/        # Primary/driving adapters (e.g. HTTP handlers)
│   │   │   └── http/       # HTTP controllers
│   │   └── secondary/      # Secondary/driven adapters (e.g. repositories)
│   │       ├── database/   # Database adapters
│   │       └── api/        # External API adapters
│   ├── application/        # Application layer
│   │   ├── dto/            # Data Transfer Objects
│   │   ├── port/           # Ports definition
│   │   │   ├── input/      # Input ports (use cases)
│   │   │   └── output/     # Output ports (services required by the app)
│   │   └── service/        # Application services implementation
│   ├── config/             # Internal configuration
│   └── domain/             # Domain layer
│       ├── entity/         # Domain entities
│       ├── repository/     # Repository interfaces
│       └── service/        # Domain services
└── pkg/                    # Public libraries that can be used by external applications
```

## Hexagonal Architecture Concepts

1. **Domain Layer**: Contains business logic and entities, completely isolated from external concerns.
2. **Application Layer**: Contains use cases that orchestrate the flow of data to and from entities.
3. **Adapters Layer**: Contains implementations of interfaces defined by the application.

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Running the Application

1. Clone the repository
2. Navigate to the project directory
3. Run the application:

```bash
go run cmd/api/main.go
```

### API Endpoints

- `GET /api/products`: Get all products
- `POST /api/products`: Create a new product
- `GET /api/products/{id}`: Get a product by ID
- `PUT /api/products/{id}`: Update a product
- `DELETE /api/products/{id}`: Delete a product

## Dependencies

This project uses minimal external dependencies to focus on the architectural patterns.

## Architecture Benefits

- **Maintainability**: Clear separation of concerns makes the codebase easier to maintain.
- **Testability**: Business logic can be tested in isolation.
- **Flexibility**: External tools and frameworks can be easily replaced.
- **Domain Focus**: Business rules are at the center, not technical details.

