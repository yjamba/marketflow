# Testing the Integrated API

This guide shows how to test the fully integrated MarketFlow API.

## Quick Start

### 1. Start the Stack

```bash
# Start PostgreSQL and Redis
docker-compose up -d postgres redis

# Wait for services to be ready
sleep 5

# Start the API
go run cmd/api/main.go
```

Or use the Makefile:
```bash
make dev-up
```

### 2. Test Health Endpoint

```bash
curl http://localhost:8080/api/v1/health
```

Expected response:
```json
{
  "status": "healthy",
  "mode": "live",
  "exchanges": [
    {"name": "exchange1", "connected": true},
    {"name": "exchange2", "connected": false},
    {"name": "exchange3", "connected": false}
  ]
}
```

## Testing with Exchange Emulators

### 1. Load Exchange Images

```bash
docker load -i exchange1_amd64.tar
docker load -i exchange2_amd64.tar
docker load -i exchange3_amd64.tar
```

### 2. Start Full Stack with Exchanges

```bash
docker-compose --profile live up -d
```

Or:
```bash
make dev-up-live
```

### 3. Check Logs

```bash
# Watch all logs
docker-compose logs -f

# Watch API logs only
docker-compose logs -f marketflow

# Or use Makefile
make logs
```

Expected output:
```
marketflow | INFO Initializing application components...
marketflow | INFO Connecting to PostgreSQL...
marketflow | INFO PostgreSQL connected successfully
marketflow | INFO Connecting to Redis...
marketflow | INFO Redis connected successfully
marketflow | INFO Connected to exchange exchange=exchange1
marketflow | INFO Connected to exchange exchange=exchange2
marketflow | INFO Connected to exchange exchange=exchange3
marketflow | INFO Application initialized successfully port=8080 exchanges=3 symbols=5
marketflow | INFO Starting HTTP server address=:8080
```

## API Testing Examples

### Latest Price (Aggregated)

```bash
# Get latest price for BTCUSDT from all exchanges
curl http://localhost:8080/api/v1/prices/latest/BTCUSDT
```

Expected response:
```json
{
  "symbol": "BTCUSDT",
  "price": 45002.50,
  "timestamp": "2025-10-10T20:30:45Z"
}
```

### Latest Price from Specific Exchange

```bash
# Get latest price from exchange1
curl http://localhost:8080/api/v1/prices/latest/exchange1/BTCUSDT
```

### Highest Price with Period

```bash
# Get highest price in last 5 minutes
curl "http://localhost:8080/api/v1/prices/highest/BTCUSDT?period=5m"

# Get highest price in last hour
curl "http://localhost:8080/api/v1/prices/highest/BTCUSDT?period=1h"
```

### Lowest Price from Exchange

```bash
# Get lowest price from exchange2 in last 10 minutes
curl "http://localhost:8080/api/v1/prices/lowest/exchange2/ETHUSDT?period=10m"
```

### Average Price

```bash
# Get average price in last 15 minutes
curl "http://localhost:8080/api/v1/prices/average/DOGEUSDT?period=15m"
```

### Mode Switching

```bash
# Switch to test mode (synthetic data)
curl -X POST http://localhost:8080/api/v1/mode/test

# Switch to live mode (real exchanges)
curl -X POST http://localhost:8080/api/v1/mode/live
```

## Testing Different Symbols

```bash
# Bitcoin
curl http://localhost:8080/api/v1/prices/latest/BTCUSDT

# Ethereum
curl http://localhost:8080/api/v1/prices/latest/ETHUSDT

# Dogecoin
curl http://localhost:8080/api/v1/prices/latest/DOGEUSDT

# Solana
curl http://localhost:8080/api/v1/prices/latest/SOLUSDT

# Toncoin
curl http://localhost:8080/api/v1/prices/latest/TONUSDT
```

## Monitoring Price Updates

### Check Logs for Price Updates

```bash
docker-compose logs -f marketflow | grep "Received price updates"
```

You should see:
```
marketflow | INFO Received price updates count=10 lastSymbol=BTCUSDT lastExchange=exchange1 lastPrice=45123.45
marketflow | INFO Received price updates count=20 lastSymbol=ETHUSDT lastExchange=exchange2 lastPrice=3205.67
```

## Testing Error Handling

### Invalid Symbol

```bash
curl http://localhost:8080/api/v1/prices/latest/INVALID
```

Expected response:
```json
{
  "error": "symbol not found"
}
```

### Invalid Exchange

```bash
curl http://localhost:8080/api/v1/prices/latest/invalid-exchange/BTCUSDT
```

### Invalid Period Format

```bash
curl "http://localhost:8080/api/v1/prices/highest/BTCUSDT?period=invalid"
```

Expected response:
```json
{
  "error": "time: invalid duration \"invalid\""
}
```

### Method Not Allowed

```bash
# POST to GET-only endpoint
curl -X POST http://localhost:8080/api/v1/prices/latest/BTCUSDT
```

Expected response:
```json
{
  "error": "method not allowed"
}
```

## Database Verification

### Connect to PostgreSQL

```bash
docker exec -it marketflow-postgres-1 psql -U postgres -d marketflow
```

### Check Price Data

```sql
-- See latest prices
SELECT * FROM price_updates ORDER BY timestamp DESC LIMIT 10;

-- See aggregated prices
SELECT * FROM aggregated_prices ORDER BY timestamp DESC LIMIT 10;

-- Count updates per exchange
SELECT exchange, COUNT(*) as count 
FROM price_updates 
GROUP BY exchange;

-- Average price by symbol
SELECT symbol, AVG(price) as avg_price 
FROM price_updates 
WHERE timestamp > NOW() - INTERVAL '1 hour'
GROUP BY symbol;
```

## Redis Verification

### Connect to Redis

```bash
docker exec -it marketflow-redis-1 redis-cli
```

### Check Cached Data

```redis
# List all keys
KEYS *

# Get latest price for BTCUSDT
GET latest:BTCUSDT

# Get latest price from specific exchange
GET latest:exchange1:BTCUSDT

# Check TTL
TTL latest:BTCUSDT
```

## Performance Testing

### Simple Load Test with curl

```bash
# Run 100 requests
for i in {1..100}; do
  curl -s http://localhost:8080/api/v1/prices/latest/BTCUSDT > /dev/null
  echo "Request $i completed"
done
```

### With Apache Bench (if installed)

```bash
# 1000 requests, 10 concurrent
ab -n 1000 -c 10 http://localhost:8080/api/v1/prices/latest/BTCUSDT
```

### With wrk (if installed)

```bash
# 30 second test, 10 connections
wrk -t10 -c10 -d30s http://localhost:8080/api/v1/prices/latest/BTCUSDT
```

## Graceful Shutdown Test

### Test Shutdown Sequence

```bash
# Start the API
docker-compose up marketflow

# In another terminal, send shutdown signal
docker-compose stop marketflow
```

Expected log output:
```
marketflow | INFO Received shutdown signal
marketflow | INFO Shutting down server gracefully...
marketflow | INFO Disconnected from exchange exchange=exchange1
marketflow | INFO Disconnected from exchange exchange=exchange2
marketflow | INFO Disconnected from exchange exchange=exchange3
marketflow | INFO Database connection closed
marketflow | INFO Server stopped successfully
```

## Troubleshooting

### API Not Starting

**Check logs:**
```bash
docker-compose logs marketflow
```

**Common issues:**
- PostgreSQL not ready → Wait longer or check health
- Redis not ready → Check Redis container status
- Port 8080 already in use → Change port in config

### Exchanges Not Connecting

**Check exchange containers:**
```bash
docker-compose ps
```

**Start exchanges:**
```bash
docker-compose --profile live up -d exchange1 exchange2 exchange3
```

### No Price Updates

**Verify exchanges are sending data:**
```bash
# Connect to exchange directly
nc exchange1 40101
# You should see JSON price updates streaming
```

**Check channel buffer:**
- Default buffer is 100 updates
- If processing is slow, updates might be dropped
- Increase buffer size in config if needed

### Database Connection Issues

**Check PostgreSQL:**
```bash
docker-compose logs postgres
```

**Test connection:**
```bash
docker exec -it marketflow-postgres-1 psql -U postgres -c "SELECT 1"
```

### Redis Connection Issues

**Check Redis:**
```bash
docker-compose logs redis
```

**Test connection:**
```bash
docker exec -it marketflow-redis-1 redis-cli ping
# Should return: PONG
```

## Next Steps

1. **Implement price processing** - Currently price updates are only logged
2. **Add metrics** - Prometheus/Grafana for monitoring
3. **Add tracing** - OpenTelemetry for distributed tracing
4. **Load testing** - Test with high volume of price updates
5. **Integration tests** - Automated API tests
6. **Documentation** - OpenAPI/Swagger specification
