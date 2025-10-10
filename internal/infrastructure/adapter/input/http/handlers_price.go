package http

import (
	"net/http"
	"time"
)

// Handler methods for latest price

// handleLatestPrice handles the latest price endpoint
func (a *MarketDataHTTPAdapter) handleLatestPrice(w http.ResponseWriter, r *http.Request, symbol string) {
	price, err := a.useCase.GetLatestPrice(r.Context(), symbol)
	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// handleLatestPriceFromExchange handles the latest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleLatestPriceFromExchange(w http.ResponseWriter, r *http.Request, exchange, symbol string) {
	price, err := a.useCase.GetLatestPriceFromExchange(r.Context(), exchange, symbol)
	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// Handler methods for highest price

// handleHighestPrice handles the highest price endpoint
func (a *MarketDataHTTPAdapter) handleHighestPrice(w http.ResponseWriter, r *http.Request, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetHighestPriceForPeriod(r.Context(), symbol, duration)
	} else {
		price, err = a.useCase.GetHighestPrice(r.Context(), symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// handleHighestPriceFromExchange handles the highest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleHighestPriceFromExchange(w http.ResponseWriter, r *http.Request, exchange, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetHighestPriceFromExchangeForPeriod(r.Context(), exchange, symbol, duration)
	} else {
		price, err = a.useCase.GetHighestPriceFromExchange(r.Context(), exchange, symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// Handler methods for lowest price

// handleLowestPrice handles the lowest price endpoint
func (a *MarketDataHTTPAdapter) handleLowestPrice(w http.ResponseWriter, r *http.Request, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetLowestPriceForPeriod(r.Context(), symbol, duration)
	} else {
		price, err = a.useCase.GetLowestPrice(r.Context(), symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// handleLowestPriceFromExchange handles the lowest price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleLowestPriceFromExchange(w http.ResponseWriter, r *http.Request, exchange, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetLowestPriceFromExchangeForPeriod(r.Context(), exchange, symbol, duration)
	} else {
		price, err = a.useCase.GetLowestPriceFromExchange(r.Context(), exchange, symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// Handler methods for average price

// handleAveragePrice handles the average price endpoint
func (a *MarketDataHTTPAdapter) handleAveragePrice(w http.ResponseWriter, r *http.Request, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetAveragePriceForPeriod(r.Context(), symbol, duration)
	} else {
		price, err = a.useCase.GetAveragePrice(r.Context(), symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// handleAveragePriceFromExchange handles the average price from a specific exchange endpoint
func (a *MarketDataHTTPAdapter) handleAveragePriceFromExchange(w http.ResponseWriter, r *http.Request, exchange, symbol string) {
	duration, err := a.parseDuration(r)
	if err != nil {
		a.writeError(w, err, http.StatusBadRequest)
		return
	}

	var price interface{}
	if duration > 0 {
		price, err = a.useCase.GetAveragePriceFromExchangeForPeriod(r.Context(), exchange, symbol, duration)
	} else {
		price, err = a.useCase.GetAveragePriceFromExchange(r.Context(), exchange, symbol)
	}

	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, price, http.StatusOK)
}

// parseDuration parses the duration from the request query parameters
func (a *MarketDataHTTPAdapter) parseDuration(r *http.Request) (time.Duration, error) {
	durationStr := r.URL.Query().Get("period")
	if durationStr == "" {
		return 0, nil // No duration specified, use default
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, err
	}

	return duration, nil
}
