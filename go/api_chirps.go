package main

import (
	"database/sql"
	"dev.null/m00shm00sh/httpd/internal/database"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"sort"
	"time"
)

func (ac *apiConf) postChirp() http.Handler {
	return ac.withJWT(ac.doPostChirp)
}
func (ac *apiConf) getAllChirps() http.Handler {
	return http.HandlerFunc(ac.doGetAllChirps)
}
func (ac *apiConf) getOneChirp() http.Handler {
	return http.HandlerFunc(ac.doGetOneChirp)
}
func (ac *apiConf) deleteChirp() http.Handler {
	return ac.withJWT(ac.doDeleteOneChirp)
}

type chirpRequest struct {
	Body string `json:"body"`
}

type chirpResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserId    string    `json:"user_id"`
}

func dbChirpToChirpResponse(row *database.Chirp) chirpResponse {
	return chirpResponse{
		row.ID.(string),
		row.CreatedAt,
		row.UpdatedAt,
		row.Body,
		row.UserID.(string),
	}
}

func (ac *apiConf) doPostChirp(w http.ResponseWriter, r *http.Request, uid string) {
	var req chirpRequest
	if err := readJson(w, r, &req); err != nil {
		ac.clientErrorWithCause(w, r, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if len(req.Body) > maxChirpLength {
		ac.clientError(w, r, http.StatusBadRequest, "chirp is too long")
		return
	}
	chirpID, err := uuid.NewV7()
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	cRow, err := ac.db.CreateChirp(r.Context(), database.CreateChirpParams{
		ID:     chirpID,
		Body:   req.Body,
		UserID: uid,
	})
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(dbChirpToChirpResponse(&cRow), w, http.StatusCreated)
}

func (ac *apiConf) doGetAllChirps(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var authorID string
	if values, ok := q["author_id"]; ok {
		if len(values) != 1 {
			ac.clientError(w, r, http.StatusBadRequest, "invalid author_id")
			return
		}
		if _, err := uuid.Parse(values[0]); err != nil {
			ac.clientError(w, r, http.StatusBadRequest, "invalid author_id")
			return
		}
		authorID = values[0]
	}
	sortDirection := "asc"
	if values, ok := q["sort"]; ok {
		if len(values) != 1 || (values[0] != "asc" && values[0] != "desc") {
			ac.clientError(w, r, http.StatusBadRequest, "invalid sort")
			return
		}
		sortDirection = values[0]
	}
	var cRows []database.Chirp
	var err error
	if authorID != "" {
		cRows, err = ac.db.GetChirpsForUser(r.Context(), authorID)
	} else {
		cRows, err = ac.db.GetAllChirps(r.Context())
	}
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	if sortDirection == "desc" {
		sort.Slice(cRows, func(i, j int) bool { return cRows[i].CreatedAt.After(cRows[j].CreatedAt) })
	} else {
		sort.Slice(cRows, func(i, j int) bool { return cRows[i].CreatedAt.Before(cRows[j].CreatedAt) })
	}
	toRet := make([]chirpResponse, len(cRows))
	for i, cRow := range cRows {
		toRet[i] = dbChirpToChirpResponse(&cRow)
	}
	_ = writeJson(toRet, w, http.StatusOK)
}

func (ac *apiConf) doGetOneChirp(w http.ResponseWriter, r *http.Request) {
	cid := r.PathValue("cid")
	if _, err := uuid.Parse(cid); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, "invalid chirp id")
		return
	}
	cRow, err := ac.db.GetChirp(r.Context(), cid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusNotFound, "chirp not found")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(dbChirpToChirpResponse(&cRow), w, http.StatusOK)
}

func (ac *apiConf) doDeleteOneChirp(w http.ResponseWriter, r *http.Request, uid string) {
	cid := r.PathValue("cid")
	if _, err := uuid.Parse(cid); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, "invalid chirp id")
		return
	}
	cRow, err := ac.db.GetChirp(r.Context(), cid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusNotFound, "chirp not found")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	if cRow.UserID.(string) != uid {
		ac.clientError(w, r, http.StatusForbidden, "forbidden")
		return
	}
	if err := ac.db.DeleteChirp(r.Context(), cid); err != nil {
		ac.serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
