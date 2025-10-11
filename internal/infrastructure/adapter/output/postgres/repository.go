package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"marketflow/internal/core/model"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// MarketDataRepository is a PostgreSQL implementation of the storage port
type MarketDataRepository struct {
	db *sql.DB
}

// NewMarketDataRepository creates a new PostgreSQL repository
func NewMarketDataRepository(db *sql.DB) *MarketDataRepository {
	return &MarketDataRepository{
		db: db,
	}
}

// SavePriceUpdate saves a price update to the database
func (r *MarketDataRepository) SavePriceUpdate(ctx context.Context, update *model.PriceUpdate) error {
	query := `
		INSERT INTO raw_price_updates (pair_name, exchange, price, timestamp)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(ctx, query,
		update.Symbol,
		update.Exchange,
		update.Price,
		update.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to save price update: %w", err)
	}

	return nil
}

// SaveAggregatedPrice saves an aggregated price record to the database
func (r *MarketDataRepository) SaveAggregatedPrice(ctx context.Context, aggregated *model.AggregatedPrice) error {
	query := `
		INSERT INTO aggregated_prices (pair_name, exchange, timestamp, average_price, min_price, max_price)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (pair_name, exchange, timestamp) 
		DO UPDATE SET
			average_price = EXCLUDED.average_price,
			min_price = EXCLUDED.min_price,
			max_price = EXCLUDED.max_price,
			updated_at = CURRENT_TIMESTAMP
	`

	_, err := r.db.ExecContext(ctx, query,
		aggregated.Symbol,
		aggregated.Exchange,
		aggregated.Timestamp,
		aggregated.AveragePrice,
		aggregated.MinPrice,
		aggregated.MaxPrice,
	)
	if err != nil {
		return fmt.Errorf("failed to save aggregated price: %w", err)
	}

	return nil
}

// SaveAggregatedPriceBatch saves a batch of aggregated price records to the database
func (r *MarketDataRepository) SaveAggregatedPriceBatch(ctx context.Context, aggregated []*model.AggregatedPrice) error {
	if len(aggregated) == 0 {
		return nil
	}

	// Start a transaction for batch insert
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Prepare the statement
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO aggregated_prices (pair_name, exchange, timestamp, average_price, min_price, max_price)
		VALUES ($1, $2, $3, $4, $5, $6)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	// Execute batch insert
	for _, agg := range aggregated {
		_, err := stmt.ExecContext(ctx,
			agg.Symbol,
			agg.Exchange,
			agg.Timestamp,
			agg.AveragePrice,
			agg.MinPrice,
			agg.MaxPrice,
		)
		if err != nil {
			return fmt.Errorf("failed to insert aggregated price: %w", err)
		}
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetLatestPrice retrieves the latest price for a symbol
func (r *MarketDataRepository) GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, average_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s", symbol)
		}
		return nil, fmt.Errorf("failed to get latest price: %w", err)
	}

	return &update, nil
}

// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
func (r *MarketDataRepository) GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, average_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1 AND exchange = $2
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol, exchange).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s on exchange %s", symbol, exchange)
		}
		return nil, fmt.Errorf("failed to get latest price from exchange: %w", err)
	}

	return &update, nil
}

// GetHighestPriceForPeriod retrieves the highest price for a symbol within a specified duration
func (r *MarketDataRepository) GetHighestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, max_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND timestamp >= $2
		ORDER BY max_price DESC, timestamp DESC
		LIMIT 1
	`

	cutoff := time.Now().Add(-duration)

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol, cutoff).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s in the specified period", symbol)
		}
		return nil, fmt.Errorf("failed to get highest price: %w", err)
	}

	return &update, nil
}

// GetHighestPriceFromExchangeForPeriod retrieves the highest price for a symbol from a specific exchange within a duration
func (r *MarketDataRepository) GetHighestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, max_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND exchange = $2
		  AND timestamp >= $3
		ORDER BY max_price DESC, timestamp DESC
		LIMIT 1
	`

	cutoff := time.Now().Add(-duration)

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol, exchange, cutoff).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s on exchange %s in the specified period", symbol, exchange)
		}
		return nil, fmt.Errorf("failed to get highest price from exchange: %w", err)
	}

	return &update, nil
}

// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
func (r *MarketDataRepository) GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, min_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND timestamp >= $2
		ORDER BY min_price ASC, timestamp DESC
		LIMIT 1
	`

	cutoff := time.Now().Add(-duration)

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol, cutoff).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s in the specified period", symbol)
		}
		return nil, fmt.Errorf("failed to get lowest price: %w", err)
	}

	return &update, nil
}

// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
func (r *MarketDataRepository) GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, min_price, timestamp
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND exchange = $2
		  AND timestamp >= $3
		ORDER BY min_price ASC, timestamp DESC
		LIMIT 1
	`

	cutoff := time.Now().Add(-duration)

	var update model.PriceUpdate
	err := r.db.QueryRowContext(ctx, query, symbol, exchange, cutoff).Scan(
		&update.Symbol,
		&update.Exchange,
		&update.Price,
		&update.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s on exchange %s in the specified period", symbol, exchange)
		}
		return nil, fmt.Errorf("failed to get lowest price from exchange: %w", err)
	}

	return &update, nil
}

// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
func (r *MarketDataRepository) GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	query := `
		SELECT 
			pair_name,
			'' as exchange,
			MAX(timestamp) as timestamp,
			AVG(average_price) as average_price,
			MIN(min_price) as min_price,
			MAX(max_price) as max_price
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND timestamp >= $2
		GROUP BY pair_name
	`

	cutoff := time.Now().Add(-duration)

	var aggregated model.AggregatedPrice
	err := r.db.QueryRowContext(ctx, query, symbol, cutoff).Scan(
		&aggregated.Symbol,
		&aggregated.Exchange,
		&aggregated.Timestamp,
		&aggregated.AveragePrice,
		&aggregated.MinPrice,
		&aggregated.MaxPrice,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s in the specified period", symbol)
		}
		return nil, fmt.Errorf("failed to get average price: %w", err)
	}

	return &aggregated, nil
}

// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
func (r *MarketDataRepository) GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	query := `
		SELECT 
			pair_name,
			exchange,
			MAX(timestamp) as timestamp,
			AVG(average_price) as average_price,
			MIN(min_price) as min_price,
			MAX(max_price) as max_price
		FROM aggregated_prices
		WHERE pair_name = $1 
		  AND exchange = $2
		  AND timestamp >= $3
		GROUP BY pair_name, exchange
	`

	cutoff := time.Now().Add(-duration)

	var aggregated model.AggregatedPrice
	err := r.db.QueryRowContext(ctx, query, symbol, exchange, cutoff).Scan(
		&aggregated.Symbol,
		&aggregated.Exchange,
		&aggregated.Timestamp,
		&aggregated.AveragePrice,
		&aggregated.MinPrice,
		&aggregated.MaxPrice,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for symbol %s on exchange %s in the specified period", symbol, exchange)
		}
		return nil, fmt.Errorf("failed to get average price from exchange: %w", err)
	}

	return &aggregated, nil
}

// GetPricesForPeriod retrieves all prices for a symbol within a specified duration
func (r *MarketDataRepository) GetPricesForPeriod(ctx context.Context, symbol string, duration time.Duration) ([]*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, price, timestamp
		FROM raw_price_updates
		WHERE pair_name = $1 
		  AND timestamp >= $2
		ORDER BY timestamp DESC
	`

	cutoff := time.Now().Add(-duration)

	rows, err := r.db.QueryContext(ctx, query, symbol, cutoff)
	if err != nil {
		return nil, fmt.Errorf("failed to get prices for period: %w", err)
	}
	defer rows.Close()

	var prices []*model.PriceUpdate
	for rows.Next() {
		var update model.PriceUpdate
		if err := rows.Scan(&update.Symbol, &update.Exchange, &update.Price, &update.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan price update: %w", err)
		}
		prices = append(prices, &update)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return prices, nil
}

// GetPricesFromExchangeForPeriod retrieves all prices for a symbol from a specific exchange within a duration
func (r *MarketDataRepository) GetPricesFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) ([]*model.PriceUpdate, error) {
	query := `
		SELECT pair_name, exchange, price, timestamp
		FROM raw_price_updates
		WHERE pair_name = $1 
		  AND exchange = $2
		  AND timestamp >= $3
		ORDER BY timestamp DESC
	`

	cutoff := time.Now().Add(-duration)

	rows, err := r.db.QueryContext(ctx, query, symbol, exchange, cutoff)
	if err != nil {
		return nil, fmt.Errorf("failed to get prices from exchange for period: %w", err)
	}
	defer rows.Close()

	var prices []*model.PriceUpdate
	for rows.Next() {
		var update model.PriceUpdate
		if err := rows.Scan(&update.Symbol, &update.Exchange, &update.Price, &update.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan price update: %w", err)
		}
		prices = append(prices, &update)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return prices, nil
}

// NewPostgresConnection creates a new PostgreSQL database connection
func NewPostgresConnection(host string, port int, user, password, database, sslMode string) (*sql.DB, error) {
	// Build connection string for pgx
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, database, sslMode)

	// Open connection using pgx driver
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

// Close closes the database connection
func (r *MarketDataRepository) Close() error {
	return r.db.Close()
}
