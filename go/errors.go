package main

import (
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

func (ac *apiConf) writeAPIError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	publicMessage string,
	cause error,
) {
	logger := ac.logger.With(
		"request_id", requestIDFromContext(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
	)
	if status >= http.StatusInternalServerError {
		logger.Error("request failed", "error", cause)
	} else if cause != nil {
		logger.Warn("request rejected", "error", cause)
	}
	_ = writeJson(errorResponse{Error: publicMessage}, w, status)
}

func (ac *apiConf) clientError(w http.ResponseWriter, r *http.Request, status int, message string) {
	ac.writeAPIError(w, r, status, message, nil)
}

func (ac *apiConf) clientErrorWithCause(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	message string,
	cause error,
) {
	ac.writeAPIError(w, r, status, message, cause)
}

func (ac *apiConf) serverError(w http.ResponseWriter, r *http.Request, cause error) {
	ac.writeAPIError(w, r, http.StatusInternalServerError, "internal server error", cause)
}
