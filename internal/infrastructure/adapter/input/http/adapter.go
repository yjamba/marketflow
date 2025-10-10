package http

import (
	"net/http"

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

// GetRouter returns the configured router with middleware
func (a *MarketDataHTTPAdapter) GetRouter() http.Handler {
	// Wrap mux with middleware
	handler := corsMiddleware(a.mux)
	handler = loggingMiddleware(handler)
	return handler
}
