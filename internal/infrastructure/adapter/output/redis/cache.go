package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"marketflow/internal/core/model"

	"github.com/go-redis/redis/v8"
)

// MarketDataCache is a Redis implementation of the cache port
type MarketDataCache struct {
	client *redis.Client
}

// NewMarketDataCache creates a new Redis cache
func NewMarketDataCache(client *redis.Client) *MarketDataCache {
	return &MarketDataCache{
		client: client,
	}
}

// SavePriceUpdate saves a price update to the cache
func (c *MarketDataCache) SavePriceUpdate(ctx context.Context, update *model.PriceUpdate) error {
	// Create keys for both symbol and exchange-specific access
	symbolKey := fmt.Sprintf("price:latest:%s", update.Symbol)
	exchangeKey := fmt.Sprintf("price:latest:%s:%s", update.Exchange, update.Symbol)
	historyKey := fmt.Sprintf("price:history:%s:%s", update.Exchange, update.Symbol)

	// Serialize the price update
	data, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("failed to marshal price update: %w", err)
	}

	// Use a pipeline for atomic operations
	pipe := c.client.Pipeline()

	// Save to symbol key (this will be the latest across all exchanges)
	pipe.Set(ctx, symbolKey, data, 1*time.Hour)

	// Save to exchange-specific key
	pipe.Set(ctx, exchangeKey, data, 1*time.Hour)

	// Add to sorted set for time-based queries (score is timestamp)
	pipe.ZAdd(ctx, historyKey, &redis.Z{
		Score:  float64(update.Timestamp.Unix()),
		Member: data,
	})

	// Set expiration on the sorted set
	pipe.Expire(ctx, historyKey, 1*time.Hour)

	// Execute the pipeline
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to save price update: %w", err)
	}

	return nil
}

// SavePriceUpdateBatch saves a batch of price updates to the cache
func (c *MarketDataCache) SavePriceUpdateBatch(ctx context.Context, updates []*model.PriceUpdate) error {
	if len(updates) == 0 {
		return nil
	}

	// Use a pipeline for batch operations
	pipe := c.client.Pipeline()

	for _, update := range updates {
		symbolKey := fmt.Sprintf("price:latest:%s", update.Symbol)
		exchangeKey := fmt.Sprintf("price:latest:%s:%s", update.Exchange, update.Symbol)
		historyKey := fmt.Sprintf("price:history:%s:%s", update.Exchange, update.Symbol)

		data, err := json.Marshal(update)
		if err != nil {
			return fmt.Errorf("failed to marshal price update: %w", err)
		}

		pipe.Set(ctx, symbolKey, data, 1*time.Hour)
		pipe.Set(ctx, exchangeKey, data, 1*time.Hour)
		pipe.ZAdd(ctx, historyKey, &redis.Z{
			Score:  float64(update.Timestamp.Unix()),
			Member: data,
		})
		pipe.Expire(ctx, historyKey, 1*time.Hour)
	}

	// Execute the pipeline
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to save batch price updates: %w", err)
	}

	return nil
}

// GetLatestPrice retrieves the latest price for a symbol from the cache
func (c *MarketDataCache) GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	key := fmt.Sprintf("price:latest:%s", symbol)

	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("price not found for symbol %s", symbol)
		}
		return nil, fmt.Errorf("failed to get latest price: %w", err)
	}

	var update model.PriceUpdate
	if err := json.Unmarshal(data, &update); err != nil {
		return nil, fmt.Errorf("failed to unmarshal price update: %w", err)
	}

	return &update, nil
}

// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange from the cache
func (c *MarketDataCache) GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	key := fmt.Sprintf("price:latest:%s:%s", exchange, symbol)

	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("price not found for symbol %s on exchange %s", symbol, exchange)
		}
		return nil, fmt.Errorf("failed to get latest price from exchange: %w", err)
	}

	var update model.PriceUpdate
	if err := json.Unmarshal(data, &update); err != nil {
		return nil, fmt.Errorf("failed to unmarshal price update: %w", err)
	}

	return &update, nil
}

// GetPricesForPeriod retrieves all prices for a symbol within a specified duration from the cache
func (c *MarketDataCache) GetPricesForPeriod(ctx context.Context, symbol string, duration time.Duration) ([]*model.PriceUpdate, error) {
	// Get prices from all known exchanges
	// We'll query the history keys for all exchanges
	pattern := fmt.Sprintf("price:history:*:%s", symbol)
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get history keys: %w", err)
	}

	if len(keys) == 0 {
		// No historical data found
		return []*model.PriceUpdate{}, nil
	}

	// Calculate the time range
	now := time.Now()
	minScore := float64(now.Add(-duration).Unix())
	maxScore := float64(now.Unix())

	// Collect all prices from all exchanges
	allUpdates := make([]*model.PriceUpdate, 0)

	for _, key := range keys {
		// Get all prices within the time range from the sorted set
		results, err := c.client.ZRangeByScore(ctx, key, &redis.ZRangeBy{
			Min: fmt.Sprintf("%f", minScore),
			Max: fmt.Sprintf("%f", maxScore),
		}).Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			return nil, fmt.Errorf("failed to get prices for key %s: %w", key, err)
		}

		// Unmarshal the results
		for _, data := range results {
			var update model.PriceUpdate
			if err := json.Unmarshal([]byte(data), &update); err != nil {
				// Skip malformed entries but continue
				continue
			}
			allUpdates = append(allUpdates, &update)
		}
	}

	return allUpdates, nil
}

// GetPricesFromExchangeForPeriod retrieves all prices for a symbol from a specific exchange within a duration from the cache
func (c *MarketDataCache) GetPricesFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) ([]*model.PriceUpdate, error) {
	key := fmt.Sprintf("price:history:%s:%s", exchange, symbol)

	// Calculate the time range
	now := time.Now()
	minScore := float64(now.Add(-duration).Unix())
	maxScore := float64(now.Unix())

	// Get all prices within the time range from the sorted set
	results, err := c.client.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: fmt.Sprintf("%f", minScore),
		Max: fmt.Sprintf("%f", maxScore),
	}).Result()
	if err != nil {
		if err == redis.Nil {
			return []*model.PriceUpdate{}, nil
		}
		return nil, fmt.Errorf("failed to get prices for period: %w", err)
	}

	// Unmarshal the results
	updates := make([]*model.PriceUpdate, 0, len(results))
	for _, data := range results {
		var update model.PriceUpdate
		if err := json.Unmarshal([]byte(data), &update); err != nil {
			// Skip malformed entries but log the error
			continue
		}
		updates = append(updates, &update)
	}

	return updates, nil
}

// DeleteExpiredData deletes expired price data from the cache
func (c *MarketDataCache) DeleteExpiredData(ctx context.Context, olderThan time.Duration) error {
	// Get all keys matching the history pattern
	keys, err := c.client.Keys(ctx, "price:history:*").Result()
	if err != nil {
		return fmt.Errorf("failed to get history keys: %w", err)
	}

	// Calculate the cutoff timestamp
	cutoff := time.Now().Add(-olderThan).Unix()

	// Use a pipeline for batch deletions
	pipe := c.client.Pipeline()

	for _, key := range keys {
		// Remove all entries with score less than cutoff
		pipe.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%d", cutoff))
	}

	// Execute the pipeline
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete expired data: %w", err)
	}

	return nil
}

// NewRedisClient creates a new Redis client
func NewRedisClient(host string, port int, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Password: password,
		DB:       db,
	})

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return client, nil
}

// NewRedisClientOptional creates a new Redis client without requiring connection
// Returns the client even if Redis is unavailable - errors will occur on use
// Uses shorter timeouts (3 seconds) for faster fallback to PostgreSQL when Redis is down
func NewRedisClientOptional(host string, port int, password string, db int) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Password:     password,
		DB:           db,
		DialTimeout:  3 * time.Second,  // Max time to establish connection
		ReadTimeout:  3 * time.Second,  // Max time to read response
		WriteTimeout: 3 * time.Second,  // Max time to write request
		PoolTimeout:  3 * time.Second,  // Max time to wait for connection from pool
		MaxRetries:   0,                // No retries for faster fallback
	})

	return client
}
