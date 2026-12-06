package main

import (
	"net/http"
)

// Health godoc
//
//	@Summary		HealthCheck
//	@Description	HealthCheck Endpoint
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200	{object} string "ok"
//
// @security ApiKeyAuth
// @router /health [get]
func (app *application) handleHealth(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":  "All Good With Health",
		"env":     app.config.env,
		"version": version,
	}

	if err := WriteJSON(w, http.StatusOK, data); err != nil {
		WriteErrorJSON(w, http.StatusInternalServerError, "err.Error()")
	}
}
