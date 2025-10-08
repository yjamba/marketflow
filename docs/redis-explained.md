# Redis Cache Breakdown - MarketFlow

## Table of Contents
1. [What is Redis?](#what-is-redis)
2. [Why Redis for MarketFlow?](#why-redis-for-marketflow)
3. [Data Structures Used](#data-structures-used)
4. [Key Naming Strategy](#key-naming-strategy)
5. [How Each Operation Works](#how-each-operation-works)
6. [Performance Characteristics](#performance-characteristics)
7. [Memory Management](#memory-management)
8. [Best Practices](#best-practices)

---

## What is Redis?

**Redis** (Remote Dictionary Server) is an in-memory data structure store that can be used as:
- **Database** - Persistent storage
- **Cache** - Fast temporary storage
- **Message Broker** - Pub/sub messaging

### Key Characteristics:
- **In-Memory**: All data is stored in RAM for lightning-fast access
- **Data Structures**: Supports strings, lists, sets, sorted sets, hashes, etc.
- **Persistence**: Can save data to disk (optional)
- **Atomic Operations**: All operations are atomic
- **Single-threaded**: Uses event loop for concurrent operations

---

## Why Redis for MarketFlow?

### 1. **Speed Requirements**
Market data needs to be accessed in **milliseconds**:
- Latest price queries: `~0.5ms`
- Batch writes: `~0.1ms per item`
- Range queries: `~1-5ms`

### 2. **High Write Throughput**
Exchanges send price updates constantly:
- 3 exchanges × 5 symbols = **15 streams**
- Updates every **500ms** = **30 writes/second**
- Peak loads can be **1000+ writes/second**

### 3. **Time-Series Data**
Price data is inherently time-based:
- Need to query "prices in last 5 minutes"
- Redis sorted sets are perfect for this
- O(log N + M) complexity

### 4. **Expiration Support**
Old data becomes irrelevant:
- Automatic TTL (Time To Live)
- No manual cleanup needed
- Memory stays bounded

---

## Data Structures Used

### 1. **Strings** (for Latest Prices)

```
Key: "price:latest:BTCUSDT"
Value: {"symbol":"BTCUSDT","exchange":"exchange1","price":50000,"timestamp":"..."}
TTL: 1 hour
```

**Why Strings?**
- Simple key-value lookup: `O(1)` complexity
- Stores JSON serialized data
- Easy to update (just SET a new value)
- Built-in expiration support

**Operations:**
- `SET key value EX 3600` - Save with 1-hour expiration
- `GET key` - Retrieve value
- `DEL key` - Delete (rarely needed due to TTL)

### 2. **Sorted Sets** (for Time-Series History)

```
Key: "price:history:exchange1:BTCUSDT"
Members: [
  Score: 1696789200 → Value: {"symbol":"BTCUSDT",...}
  Score: 1696789201 → Value: {"symbol":"BTCUSDT",...}
  Score: 1696789202 → Value: {"symbol":"BTCUSDT",...}
]
```

**Why Sorted Sets?**
- Automatically sorted by score (timestamp)
- Range queries by time: `O(log N + M)`
- Can get "all prices between time X and Y"
- Efficient removal of old data

**Operations:**
- `ZADD key score member` - Add price with timestamp
- `ZRANGEBYSCORE key min max` - Get prices in time range
- `ZREMRANGEBYSCORE key min max` - Remove old prices

---

## Key Naming Strategy

### Pattern: `namespace:type:identifier`

### 1. **Latest Price (All Exchanges)**
```
price:latest:BTCUSDT
price:latest:ETHUSDT
price:latest:SOLUSDT
```
- Stores the most recent price from ANY exchange
- Updated whenever ANY exchange sends new data
- Fast lookup for "current market price"

### 2. **Latest Price (Specific Exchange)**
```
price:latest:exchange1:BTCUSDT
price:latest:exchange2:BTCUSDT
price:latest:exchange3:BTCUSDT
```
- Stores exchange-specific latest price
- Useful for arbitrage or exchange comparison
- Each exchange has independent updates

### 3. **Historical Prices (Time-Series)**
```
price:history:exchange1:BTCUSDT
price:history:exchange2:ETHUSDT
```
- Sorted by timestamp (Unix seconds)
- Enables time-range queries
- Per-exchange for better organization

---

## How Each Operation Works

### 1. **SavePriceUpdate** - Single Price Save

```go
update := &model.PriceUpdate{
    Symbol:    "BTCUSDT",
    Exchange:  "exchange1",
    Price:     50000.00,
    Timestamp: time.Now(),
}
cache.SavePriceUpdate(ctx, update)
```

**What Happens Internally:**

```
Step 1: Serialize to JSON
  {"symbol":"BTCUSDT","exchange":"exchange1","price":50000,"timestamp":"2025-10-08T12:00:00Z"}

Step 2: Create Pipeline (for atomicity)
  pipe = client.Pipeline()

Step 3: Add operations to pipeline
  pipe.SET("price:latest:BTCUSDT", json, 1h)
  pipe.SET("price:latest:exchange1:BTCUSDT", json, 1h)
  pipe.ZADD("price:history:exchange1:BTCUSDT", timestamp, json)
  pipe.EXPIRE("price:history:exchange1:BTCUSDT", 1h)

Step 4: Execute all at once
  pipe.Exec() // All 4 operations happen atomically
```

**Redis Commands Executed:**
```redis
SET price:latest:BTCUSDT {...} EX 3600
SET price:latest:exchange1:BTCUSDT {...} EX 3600
ZADD price:history:exchange1:BTCUSDT 1696789200 {...}
EXPIRE price:history:exchange1:BTCUSDT 3600
```

**Why Pipeline?**
- **Atomicity**: All operations succeed or all fail
- **Performance**: Single network round-trip instead of 4
- **Consistency**: No partial updates

---

### 2. **SavePriceUpdateBatch** - Batch Save

```go
updates := []*model.PriceUpdate{
    {Symbol: "BTCUSDT", Exchange: "exchange1", Price: 50000, ...},
    {Symbol: "ETHUSDT", Exchange: "exchange1", Price: 3000, ...},
    {Symbol: "SOLUSDT", Exchange: "exchange1", Price: 100, ...},
}
cache.SavePriceUpdateBatch(ctx, updates)
```

**What Happens:**

```
For each update in batch:
  1. Serialize to JSON
  2. Add 4 operations to pipeline:
     - SET price:latest:{symbol}
     - SET price:latest:{exchange}:{symbol}
     - ZADD price:history:{exchange}:{symbol}
     - EXPIRE price:history:{exchange}:{symbol}

After loop:
  Execute entire pipeline (12 operations for 3 updates)
```

**Performance Gain:**
- Without batch: 3 updates = 3 network round-trips
- With batch: 3 updates = 1 network round-trip
- **Speed improvement: ~3x**

---

### 3. **GetLatestPrice** - Retrieve Current Price

```go
price, err := cache.GetLatestPrice(ctx, "BTCUSDT")
```

**What Happens:**

```
Step 1: Construct key
  key = "price:latest:BTCUSDT"

Step 2: GET from Redis
  data = client.GET(key)

Step 3: Deserialize JSON
  json.Unmarshal(data, &update)

Step 4: Return
  return update
```

**Redis Command:**
```redis
GET price:latest:BTCUSDT
```

**Response Time:** ~0.5ms

---

### 4. **GetPricesFromExchangeForPeriod** - Time-Range Query

```go
prices, err := cache.GetPricesFromExchangeForPeriod(
    ctx, 
    "exchange1", 
    "BTCUSDT", 
    5*time.Minute,
)
```

**What Happens:**

```
Step 1: Calculate time range
  now = time.Now()           // 2025-10-08 12:05:00
  minScore = now - 5min      // 2025-10-08 12:00:00 → Unix: 1696789200
  maxScore = now             // 2025-10-08 12:05:00 → Unix: 1696789500

Step 2: Query sorted set
  results = ZRANGEBYSCORE("price:history:exchange1:BTCUSDT", 1696789200, 1696789500)

Step 3: Deserialize each result
  For each JSON string in results:
    json.Unmarshal(data, &update)
    append to updates array

Step 4: Return array
  return updates
```

**Redis Command:**
```redis
ZRANGEBYSCORE price:history:exchange1:BTCUSDT 1696789200 1696789500
```

**How Sorted Set Works:**
```
Internal Structure (Binary Search Tree):
           1696789300 (12:01:40)
          /                      \
   1696789200 (12:00:00)    1696789400 (12:03:20)
                                         \
                                    1696789500 (12:05:00)

Query: Get all between 12:00:00 and 12:05:00
1. Binary search to find start: O(log N)
2. Iterate through range: O(M)
3. Total: O(log N + M)
```

---

### 5. **DeleteExpiredData** - Cleanup Old Data

```go
err := cache.DeleteExpiredData(ctx, 24*time.Hour)
```

**What Happens:**

```
Step 1: Find all history keys
  keys = KEYS("price:history:*")
  // Returns: ["price:history:exchange1:BTCUSDT", "price:history:exchange2:ETHUSDT", ...]

Step 2: Calculate cutoff
  cutoff = now - 24 hours → Unix timestamp

Step 3: Create pipeline
  For each key:
    pipe.ZREMRANGEBYSCORE(key, "-inf", cutoff)

Step 4: Execute
  pipe.Exec() // Removes all old entries at once
```

**Redis Commands:**
```redis
KEYS price:history:*
ZREMRANGEBYSCORE price:history:exchange1:BTCUSDT -inf 1696702800
ZREMRANGEBYSCORE price:history:exchange2:BTCUSDT -inf 1696702800
...
```

---

## Performance Characteristics

### Time Complexity

| Operation | Complexity | Typical Time |
|-----------|-----------|--------------|
| SavePriceUpdate | O(log N) | 1-2ms |
| SavePriceUpdateBatch (100) | O(N log M) | 10-15ms |
| GetLatestPrice | O(1) | 0.5-1ms |
| GetLatestPriceFromExchange | O(1) | 0.5-1ms |
| GetPricesFromExchangeForPeriod | O(log N + M) | 1-5ms |
| DeleteExpiredData | O(N log M) | 10-50ms |

### Memory Usage

**Per Price Update:**
```json
{
  "symbol": "BTCUSDT",      // ~10 bytes
  "exchange": "exchange1",  // ~12 bytes
  "price": 50000.50,        // ~8 bytes
  "timestamp": "2025-..."   // ~30 bytes
}
Total: ~60 bytes + JSON overhead = ~100 bytes
```

**For 3 Exchanges × 5 Symbols × 1 Hour @ 500ms Updates:**
```
Updates per hour: 3 × 5 × (3600 / 0.5) = 108,000 updates
Memory per hour: 108,000 × 100 bytes = 10.8 MB
With overhead: ~20 MB per hour
```

**With 1-Hour TTL:**
- Maximum memory: ~20 MB
- After TTL expiration: Auto-cleanup
- Stable memory footprint

---

## Memory Management

### 1. **TTL (Time To Live)**

Every key has automatic expiration:
```go
pipe.Set(ctx, key, data, 1*time.Hour)  // Expires in 1 hour
pipe.Expire(ctx, key, 1*time.Hour)     // Explicit expiration
```

**How it works:**
- Redis tracks expiration in internal data structure
- Background task checks expired keys
- Automatic deletion when accessed or during cleanup
- No manual intervention needed

### 2. **Eviction Policies**

If Redis runs out of memory:
```
maxmemory-policy allkeys-lru
```
- **allkeys-lru**: Evict least recently used keys
- Ensures latest data stays in memory
- Older data is removed first

### 3. **Persistence Options**

**RDB (Redis Database):**
- Snapshot at intervals
- Fast restart
- Some data loss possible

**AOF (Append Only File):**
- Log every write
- More durable
- Slower restart

**For MarketFlow:**
- Cache-only use case
- RDB snapshots sufficient
- Data loss acceptable (can refetch from exchanges)

---

## Best Practices

### 1. **Always Use Pipelines for Multiple Operations**

❌ **Bad:**
```go
for _, update := range updates {
    client.Set(ctx, key1, data, ttl)
    client.Set(ctx, key2, data, ttl)
    client.ZAdd(ctx, key3, score, data)
}
// 3N network round-trips
```

✅ **Good:**
```go
pipe := client.Pipeline()
for _, update := range updates {
    pipe.Set(ctx, key1, data, ttl)
    pipe.Set(ctx, key2, data, ttl)
    pipe.ZAdd(ctx, key3, score, data)
}
pipe.Exec()
// 1 network round-trip
```

### 2. **Set Appropriate TTLs**

```go
// Match your use case
pipe.Set(ctx, key, data, 1*time.Hour)    // Recent prices
pipe.Set(ctx, key, data, 24*time.Hour)   // Historical data
pipe.Set(ctx, key, data, 0)               // No expiration (careful!)
```

### 3. **Handle Redis Unavailability**

```go
latest, err := cache.GetLatestPrice(ctx, symbol)
if err != nil {
    // Fallback to database or return error
    return fallbackSource.GetPrice(symbol)
}
```

### 4. **Use Appropriate Data Structures**

| Use Case | Data Structure | Why |
|----------|----------------|-----|
| Latest value | String | O(1) access |
| Time-series | Sorted Set | Range queries |
| Unique items | Set | Membership tests |
| Lists | List | FIFO/LIFO queues |
| Complex objects | Hash | Field-level updates |

### 5. **Monitor Memory Usage**

```bash
# Check Redis memory
redis-cli INFO memory

# Check key count
redis-cli DBSIZE

# Check specific key TTL
redis-cli TTL price:latest:BTCUSDT
```

---

## Common Issues & Solutions

### Issue 1: Memory Growing Unbounded

**Cause:** Keys without TTL
**Solution:** Always set expiration
```go
pipe.Set(ctx, key, data, 1*time.Hour)  // ✅
pipe.Set(ctx, key, data, 0)             // ❌
```

### Issue 2: Slow Queries

**Cause:** KEYS command in production
**Solution:** Use SCAN instead
```go
// ❌ Bad - blocks entire Redis
keys := client.Keys(ctx, "price:*").Result()

// ✅ Good - non-blocking iteration
iter := client.Scan(ctx, 0, "price:*", 0).Iterator()
for iter.Next(ctx) {
    key := iter.Val()
}
```

### Issue 3: Data Loss

**Cause:** Redis restart without persistence
**Solution:** Enable RDB snapshots
```
save 900 1
save 300 10
save 60 10000
```

### Issue 4: Connection Timeouts

**Cause:** Network issues or Redis overload
**Solution:** Use connection pooling and retries
```go
client := redis.NewClient(&redis.Options{
    PoolSize:     10,
    MinIdleConns: 5,
    MaxRetries:   3,
})
```

---

## Summary

### Key Takeaways

1. **Redis = Speed**: In-memory storage for microsecond latency
2. **Strings for Latest**: Simple O(1) lookups
3. **Sorted Sets for History**: Efficient time-range queries
4. **Pipelines for Batches**: Reduce network overhead
5. **TTL for Memory**: Automatic cleanup prevents bloat
6. **Atomic Operations**: Pipelines ensure consistency

### MarketFlow Benefits

- **Fast Reads**: API responses in <1ms
- **High Throughput**: Handle 1000+ writes/second
- **Time Queries**: "Last 5 minutes" in ~2ms
- **Auto-Cleanup**: No manual memory management
- **Reliability**: Atomic operations prevent corruption

Redis powers MarketFlow's real-time price caching, making it possible to serve market data at scale with minimal latency! 🚀
