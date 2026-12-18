package main

import (
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"net/http"
)

func (ac *apiConf) polkaWebhook() http.Handler {
	return ac.withPolka(ac.doPolka)
}

type polkaRequest struct {
	Event string `json:"event"`
	Data  struct {
		Uid string `json:"user_id"`
	} `json:"data"`
}

func (ac *apiConf) doPolka(w http.ResponseWriter, r *http.Request) {
	var req polkaRequest
	if err := readJson(w, r, &req); err != nil {
		ac.clientErrorWithCause(w, r, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if req.Event == "" {
		ac.clientError(w, r, http.StatusBadRequest, "invalid event")
		return
	}
	if req.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if _, err := uuid.Parse(req.Data.Uid); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, "invalid user_id")
		return
	}
	if _, err := ac.db.UpgradeUser(r.Context(), req.Data.Uid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusNotFound, "user not found")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
