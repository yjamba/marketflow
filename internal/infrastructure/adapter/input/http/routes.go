package http

// SetupRoutes sets up the HTTP routes
func (a *MarketDataHTTPAdapter) SetupRoutes() {
	// Health check
	a.mux.HandleFunc("/api/v1/health", a.handleHealth)

	// Latest price endpoints
	a.mux.HandleFunc("/api/v1/prices/latest/", a.handleLatestPriceRouting)

	// Highest price endpoints
	a.mux.HandleFunc("/api/v1/prices/highest/", a.handleHighestPriceRouting)

	// Lowest price endpoints
	a.mux.HandleFunc("/api/v1/prices/lowest/", a.handleLowestPriceRouting)

	// Average price endpoints
	a.mux.HandleFunc("/api/v1/prices/average/", a.handleAveragePriceRouting)

	// Mode switching endpoints
	a.mux.HandleFunc("/api/v1/mode/live", a.handleSwitchToLiveMode)
	a.mux.HandleFunc("/api/v1/mode/test", a.handleSwitchToTestMode)
}
