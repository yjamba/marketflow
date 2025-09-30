package http

import (
	"net/http"
	"strings"
	"time"

	"marketflow/internal/app/port/input"
)

// MarketDataHTTPAdapter adapts the HTTP interface to the application layer
type MarketDataHTTPAdapter struct {
	useCase input.MarketDataUseCaseInputPort
	mux     *http.ServeMux
}

// NewMarketDataHTTPAdapter creates a new HTTP adapter
func NewMarketDataHTTPAdapter(useCase input.MarketDataUseCaseInputPort) *MarketDataHTTPAdapter {
	adapter := &MarketDataHTTPAdapter{
		useCase: useCase,
		mux:     http.NewServeMux(),
	}
	adapter.SetupRoutes()
	return adapter
}

// SetupRoutes sets up the HTTP routes
func (a *MarketDataHTTPAdapter) SetupRoutes() {
	// Health check endpoint
	a.mux.HandleFunc("/health", a.handleHealth)
	
	// Latest price endpoints
	a.mux.HandleFunc("/api/v1/latest/", a.routeLatestPrice)
	
	// Highest price endpoints
	a.mux.HandleFunc("/api/v1/highest/", a.routeHighestPrice)
	
	// Lowest price endpoints
	a.mux.HandleFunc("/api/v1/lowest/", a.routeLowestPrice)
	
	// Average price endpoints
	a.mux.HandleFunc("/api/v1/average/", a.routeAveragePrice)
	
	// Mode switching endpoints
	a.mux.HandleFunc("/api/v1/mode/live", a.handleSwitchToLiveMode)
	a.mux.HandleFunc("/api/v1/mode/test", a.handleSwitchToTestMode)
}

// GetRouter returns the configured router
func (a *MarketDataHTTPAdapter) GetRouter() http.Handler {
	return a.mux
}

// routeLatestPrice routes latest price requests based on URL path
func (a *MarketDataHTTPAdapter) routeLatestPrice(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/latest/")
	if path == "" {
		a.handleLatestPrice(w, r)
		return
	}
	
	// Check if it's a symbol request (/api/v1/latest/{symbol})
	if !strings.Contains(path, "/") {
		a.handleLatestPrice(w, r)
		return
	}
	
	// Check if it's an exchange-specific request (/api/v1/latest/{symbol}/{exchange})
	a.handleLatestPriceFromExchange(w, r)
}

// routeHighestPrice routes highest price requests based on URL path
func (a *MarketDataHTTPAdapter) routeHighestPrice(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/highest/")
	if path == "" {
		a.handleHighestPrice(w, r)
		return
	}
	
	if !strings.Contains(path, "/") {
		a.handleHighestPrice(w, r)
		return
	}
	
	a.handleHighestPriceFromExchange(w, r)
}

// routeLowestPrice routes lowest price requests based on URL path
func (a *MarketDataHTTPAdapter) routeLowestPrice(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/lowest/")
	if path == "" {
		a.handleLowestPrice(w, r)
		return
	}
	
	if !strings.Contains(path, "/") {
		a.handleLowestPrice(w, r)
		return
	}
	
	a.handleLowestPriceFromExchange(w, r)
}

// routeAveragePrice routes average price requests based on URL path
func (a *MarketDataHTTPAdapter) routeAveragePrice(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/average/")
	if path == "" {
		a.handleAveragePrice(w, r)
		return
	}
	
	if !strings.Contains(path, "/") {
		a.handleAveragePrice(w, r)
		return
	}
	
	a.handleAveragePriceFromExchange(w, r)
}

// extractPathParams extracts symbol and exchange from URL path
func (a *MarketDataHTTPAdapter) extractPathParams(r *http.Request, prefix string) (symbol, exchange string) {
	path := strings.TrimPrefix(r.URL.Path, prefix)
	parts := strings.Split(strings.Trim(path, "/"), "/")
	
	if len(parts) >= 1 && parts[0] != "" {
		symbol = parts[0]
	}
	if len(parts) >= 2 && parts[1] != "" {
		exchange = parts[1]
	}
	
	return symbol, exchange
}

// handleLatestPrice handles the latest price endpoint
func (a *MarketDataHTTPAdapter) handleLatestPrice(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleLatestPriceFromExchange handles the latest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleLatestPriceFromExchange(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleHighestPrice handles the highest price endpoint
func (a *MarketDataHTTPAdapter) handleHighestPrice(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleHighestPriceFromExchange handles the highest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleHighestPriceFromExchange(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleLowestPrice handles the lowest price endpoint
func (a *MarketDataHTTPAdapter) handleLowestPrice(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleLowestPriceFromExchange handles the lowest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleLowestPriceFromExchange(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleAveragePrice handles the average price endpoint
func (a *MarketDataHTTPAdapter) handleAveragePrice(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleAveragePriceFromExchange handles the average price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleAveragePriceFromExchange(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleSwitchToLiveMode handles the switch to live mode endpoint
func (a *MarketDataHTTPAdapter) handleSwitchToLiveMode(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleSwitchToTestMode handles the switch to test mode endpoint
func (a *MarketDataHTTPAdapter) handleSwitchToTestMode(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// handleHealth handles the health check endpoint
func (a *MarketDataHTTPAdapter) handleHealth(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted per request
}

// parseDuration parses the duration from the request query parameters
func (a *MarketDataHTTPAdapter) parseDuration(r *http.Request) (time.Duration, error) {
	// Implementation omitted per request
	return 0, nil
}

// writeJSON writes a JSON response
func (a *MarketDataHTTPAdapter) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	// Implementation omitted per request
}

// writeError writes an error response
func (a *MarketDataHTTPAdapter) writeError(w http.ResponseWriter, err error, statusCode int) {
	// Implementation omitted per request
}
