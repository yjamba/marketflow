#!/bin/bash

echo "======================================================================"
echo "PostgreSQL Fallback Test (Redis is OFF)"
echo "======================================================================"
echo ""

echo "1. Checking Redis status..."
if docker ps | grep -q marketflow-redis; then
    echo "   ❌ Redis is RUNNING - this test requires Redis to be OFF"
    echo "   Run: docker stop marketflow-redis-1"
    exit 1
else
    echo "   ✓ Redis is OFF"
fi
echo ""

echo "2. Testing Latest Prices (one per symbol, any exchange)..."
for symbol in BTCUSDT ETHUSDT DOGEUSDT; do
    response=$(timeout 5 curl -s "http://localhost:8080/api/v1/prices/latest/$symbol")
    price=$(echo "$response" | grep -o '"price":[0-9.]*' | cut -d: -f2)
    exchange=$(echo "$response" | grep -o '"exchange":"[^"]*"' | cut -d'"' -f4)
    timestamp=$(echo "$response" | grep -o '"timestamp":"[^"]*"' | cut -d'"' -f4)
    echo "   $symbol: \$${price} from ${exchange} at ${timestamp}"
done
echo ""

echo "3. Testing Exchange-Specific Prices for BTCUSDT..."
for ex in exchange1 exchange2 exchange3; do
    response=$(timeout 5 curl -s "http://localhost:8080/api/v1/prices/latest/$ex/BTCUSDT")
    price=$(echo "$response" | grep -o '"price":[0-9.]*' | cut -d: -f2)
    timestamp=$(echo "$response" | grep -o '"timestamp":"[^"]*"' | cut -d'"' -f4)
    echo "   $ex: \$${price} at ${timestamp}"
done
echo ""

echo "4. Testing Price Updates Over Time (2-second intervals)..."
for i in 1 2 3; do
    echo "   Check $i:"
    for ex in exchange1 exchange2 exchange3; do
        response=$(timeout 5 curl -s "http://localhost:8080/api/v1/prices/latest/$ex/ETHUSDT")
        price=$(echo "$response" | grep -o '"price":[0-9.]*' | cut -d: -f2)
        timestamp=$(echo "$response" | grep -o '"timestamp":"[^"]*"' | cut -d'"' -f4 | cut -d'T' -f2 | cut -d'.' -f1)
        echo "      $ex: \$${price} at ${timestamp}"
    done
    if [ $i -lt 3 ]; then
        echo "      (waiting 2 seconds...)"
        sleep 2
    fi
done
echo ""

echo "5. Verifying PostgreSQL Data..."
docker exec marketflow-postgres-1 psql -U postgres -d marketflow -c "
SELECT 
    pair_name, 
    exchange, 
    COUNT(*) as total_updates,
    TO_CHAR(MAX(timestamp), 'HH24:MI:SS') as last_update_time
FROM raw_price_updates 
GROUP BY pair_name, exchange 
ORDER BY pair_name, exchange
LIMIT 6;
" 2>/dev/null
echo ""

echo "======================================================================"
echo "Test Complete!"
echo "======================================================================"
echo ""
echo "Expected Results:"
echo "  ✓ All API endpoints return data (no errors)"
echo "  ✓ Each exchange has different prices"
echo "  ✓ Prices and timestamps update over time"
echo "  ✓ PostgreSQL shows continuous updates for all exchanges"
echo ""
