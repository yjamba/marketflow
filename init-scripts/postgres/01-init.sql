-- MarketFlow Database Initialization Script
-- This script creates the necessary tables and indexes for the MarketFlow application

-- Create database if it doesn't exist (handled by docker-compose environment variables)
-- CREATE DATABASE IF NOT EXISTS marketflow;

-- Connect to the marketflow database
\c marketflow;

-- Create extension for UUID generation if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create aggregated market data table
-- This table stores the aggregated price data (min, max, average) for each minute
CREATE TABLE IF NOT EXISTS aggregated_prices (
    id SERIAL PRIMARY KEY,
    pair_name VARCHAR(20) NOT NULL,
    exchange VARCHAR(50) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    average_price DECIMAL(18, 8) NOT NULL,
    min_price DECIMAL(18, 8) NOT NULL,
    max_price DECIMAL(18, 8) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create raw price updates table (optional, for debugging/audit purposes)
-- This table can store individual price updates if needed for troubleshooting
CREATE TABLE IF NOT EXISTS raw_price_updates (
    id SERIAL PRIMARY KEY,
    pair_name VARCHAR(20) NOT NULL,
    exchange VARCHAR(50) NOT NULL,
    price DECIMAL(18, 8) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
-- Index on pair_name and timestamp for time-series queries
CREATE INDEX IF NOT EXISTS idx_aggregated_prices_pair_timestamp 
ON aggregated_prices (pair_name, timestamp DESC);

-- Index on exchange and pair for exchange-specific queries
CREATE INDEX IF NOT EXISTS idx_aggregated_prices_exchange_pair 
ON aggregated_prices (exchange, pair_name, timestamp DESC);

-- Index on timestamp for time-based queries
CREATE INDEX IF NOT EXISTS idx_aggregated_prices_timestamp 
ON aggregated_prices (timestamp DESC);

-- Composite index for the most common query pattern
CREATE INDEX IF NOT EXISTS idx_aggregated_prices_common_query 
ON aggregated_prices (pair_name, exchange, timestamp DESC);

-- Raw price updates indexes
CREATE INDEX IF NOT EXISTS idx_raw_price_updates_pair_timestamp 
ON raw_price_updates (pair_name, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_raw_price_updates_exchange_pair 
ON raw_price_updates (exchange, pair_name, timestamp DESC);

-- Create a view for latest prices across all exchanges
CREATE OR REPLACE VIEW latest_prices AS
SELECT DISTINCT ON (pair_name, exchange)
    pair_name,
    exchange,
    average_price as price,
    timestamp
FROM aggregated_prices
ORDER BY pair_name, exchange, timestamp DESC;

-- Create a view for latest prices (best across all exchanges)
CREATE OR REPLACE VIEW latest_best_prices AS
SELECT DISTINCT ON (pair_name)
    pair_name,
    exchange,
    average_price as price,
    timestamp
FROM aggregated_prices
ORDER BY pair_name, timestamp DESC;

-- Create function to clean up old data (data retention)
CREATE OR REPLACE FUNCTION cleanup_old_data(retention_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete aggregated prices older than retention period
    DELETE FROM aggregated_prices 
    WHERE timestamp < CURRENT_TIMESTAMP - INTERVAL '1 day' * retention_days;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    -- Delete raw price updates older than retention period (if table is used)
    DELETE FROM raw_price_updates 
    WHERE timestamp < CURRENT_TIMESTAMP - INTERVAL '1 day' * retention_days;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create function to get price statistics for a time period
CREATE OR REPLACE FUNCTION get_price_stats(
    p_pair_name VARCHAR(20),
    p_exchange VARCHAR(50) DEFAULT NULL,
    p_period_minutes INTEGER DEFAULT 60
)
RETURNS TABLE(
    highest_price DECIMAL(18, 8),
    lowest_price DECIMAL(18, 8),
    avg_price DECIMAL(18, 8),
    price_count BIGINT
) AS $$
BEGIN
    IF p_exchange IS NULL THEN
        -- Get stats across all exchanges
        RETURN QUERY
        SELECT 
            MAX(ap.max_price) as highest_price,
            MIN(ap.min_price) as lowest_price,
            AVG(ap.average_price)::DECIMAL(18, 8) as avg_price,
            COUNT(*)::BIGINT as price_count
        FROM aggregated_prices ap
        WHERE ap.pair_name = p_pair_name
        AND ap.timestamp >= CURRENT_TIMESTAMP - INTERVAL '1 minute' * p_period_minutes;
    ELSE
        -- Get stats for specific exchange
        RETURN QUERY
        SELECT 
            MAX(ap.max_price) as highest_price,
            MIN(ap.min_price) as lowest_price,
            AVG(ap.average_price)::DECIMAL(18, 8) as avg_price,
            COUNT(*)::BIGINT as price_count
        FROM aggregated_prices ap
        WHERE ap.pair_name = p_pair_name
        AND ap.exchange = p_exchange
        AND ap.timestamp >= CURRENT_TIMESTAMP - INTERVAL '1 minute' * p_period_minutes;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Insert sample data for testing (optional)
INSERT INTO aggregated_prices (pair_name, exchange, timestamp, average_price, min_price, max_price) VALUES
('BTCUSDT', 'exchange1', CURRENT_TIMESTAMP - INTERVAL '1 minute', 45000.50, 44950.00, 45100.00),
('BTCUSDT', 'exchange2', CURRENT_TIMESTAMP - INTERVAL '1 minute', 45010.75, 44980.25, 45080.50),
('BTCUSDT', 'exchange3', CURRENT_TIMESTAMP - INTERVAL '1 minute', 44995.25, 44920.00, 45070.00),
('ETHUSDT', 'exchange1', CURRENT_TIMESTAMP - INTERVAL '1 minute', 3200.75, 3190.50, 3210.25),
('ETHUSDT', 'exchange2', CURRENT_TIMESTAMP - INTERVAL '1 minute', 3205.50, 3195.00, 3215.75),
('DOGEUSDT', 'exchange1', CURRENT_TIMESTAMP - INTERVAL '1 minute', 0.08450, 0.08420, 0.08480),
('SOLUSDT', 'exchange1', CURRENT_TIMESTAMP - INTERVAL '1 minute', 145.50, 144.75, 146.25),
('TONUSDT', 'exchange1', CURRENT_TIMESTAMP - INTERVAL '1 minute', 5.75, 5.70, 5.80);


-- Create trigger to automatically update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_aggregated_prices_updated_at
    BEFORE UPDATE ON aggregated_prices
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Grant permissions (adjust as needed for your environment)
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO marketflow_user;
-- GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO marketflow_user;
-- GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO marketflow_user;

-- Display table information
\dt
\di

-- Success message
SELECT 'MarketFlow database initialization completed successfully!' as message;
