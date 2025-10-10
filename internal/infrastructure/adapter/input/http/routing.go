package http

import (
	"net/http"
	"strings"
)

// Routing handlers that parse path and delegate to specific handlers

// handleLatestPriceRouting routes latest price requests
func (a *MarketDataHTTPAdapter) handleLatestPriceRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	// Parse path: /api/v1/prices/latest/{symbol} or /api/v1/prices/latest/{exchange}/{symbol}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/prices/latest/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 && parts[0] != "" {
		// /api/v1/prices/latest/{symbol}
		a.handleLatestPrice(w, r, parts[0])
	} else if len(parts) == 2 {
		// /api/v1/prices/latest/{exchange}/{symbol}
		a.handleLatestPriceFromExchange(w, r, parts[0], parts[1])
	} else {
		a.writeError(w, &badRequestError{"invalid path"}, http.StatusBadRequest)
	}
}

// handleHighestPriceRouting routes highest price requests
func (a *MarketDataHTTPAdapter) handleHighestPriceRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/prices/highest/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 && parts[0] != "" {
		a.handleHighestPrice(w, r, parts[0])
	} else if len(parts) == 2 {
		a.handleHighestPriceFromExchange(w, r, parts[0], parts[1])
	} else {
		a.writeError(w, &badRequestError{"invalid path"}, http.StatusBadRequest)
	}
}

// handleLowestPriceRouting routes lowest price requests
func (a *MarketDataHTTPAdapter) handleLowestPriceRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/prices/lowest/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 && parts[0] != "" {
		a.handleLowestPrice(w, r, parts[0])
	} else if len(parts) == 2 {
		a.handleLowestPriceFromExchange(w, r, parts[0], parts[1])
	} else {
		a.writeError(w, &badRequestError{"invalid path"}, http.StatusBadRequest)
	}
}

// handleAveragePriceRouting routes average price requests
func (a *MarketDataHTTPAdapter) handleAveragePriceRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/prices/average/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 && parts[0] != "" {
		a.handleAveragePrice(w, r, parts[0])
	} else if len(parts) == 2 {
		a.handleAveragePriceFromExchange(w, r, parts[0], parts[1])
	} else {
		a.writeError(w, &badRequestError{"invalid path"}, http.StatusBadRequest)
	}
}
