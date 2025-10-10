package http

import (
	"net/http"
)

// handleSwitchToLiveMode handles the switch to live mode endpoint
func (a *MarketDataHTTPAdapter) handleSwitchToLiveMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	err := a.useCase.SwitchToLiveMode(r.Context())
	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, map[string]string{"status": "switched to live mode"}, http.StatusOK)
}

// handleSwitchToTestMode handles the switch to test mode endpoint
func (a *MarketDataHTTPAdapter) handleSwitchToTestMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	err := a.useCase.SwitchToTestMode(r.Context())
	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, map[string]string{"status": "switched to test mode"}, http.StatusOK)
}

// handleHealth handles the health check endpoint
func (a *MarketDataHTTPAdapter) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, &methodNotAllowedError{}, http.StatusMethodNotAllowed)
		return
	}

	status, err := a.useCase.GetSystemStatus(r.Context())
	if err != nil {
		a.writeError(w, err, http.StatusInternalServerError)
		return
	}

	a.writeJSON(w, status, http.StatusOK)
}
