package http

import (
	"net/http"
	"os"
)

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

	// Serve static files (dashboard) - MUST be last to act as catch-all
	a.mux.HandleFunc("/", a.handleStaticFiles)
}

// handleStaticFiles serves static files from the static directory
func (a *MarketDataHTTPAdapter) handleStaticFiles(w http.ResponseWriter, r *http.Request) {
	// Only serve GET requests
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	// Only serve for root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Try to find the static directory
	staticPaths := []string{
		"./static/index.html",
		"/root/static/index.html", // Docker path
		"../static/index.html",
	}

	var indexPath string
	for _, path := range staticPaths {
		if _, err := os.Stat(path); err == nil {
			indexPath = path
			break
		}
	}

	if indexPath == "" {
		// Fallback: serve a simple message
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`
			<!DOCTYPE html>
			<html>
			<head><title>MarketFlow API</title></head>
			<body>
				<h1>MarketFlow API</h1>
				<p>API is running. Dashboard not found.</p>
				<ul>
					<li><a href="/api/v1/health">Health Check</a></li>
					<li><a href="/api/v1/prices/latest/BTCUSDT">Latest BTCUSDT Price</a></li>
				</ul>
			</body>
			</html>
		`))
		return
	}

	// Set content type and serve the file
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, indexPath)
}
