package main

import (
	"database/sql"
	"dev.null/m00shm00sh/httpd/internal/database"
	"errors"
	"net/http"
	"time"
)

func (ac *apiConf) loginUser() http.Handler {
	return http.HandlerFunc(ac.doLoginUser)
}
func (ac *apiConf) refresh() http.Handler {
	return ac.withBearerToken(ac.doRefresh)
}
func (ac *apiConf) revoke() http.Handler {
	return ac.withBearerToken(ac.doRevoke)
}

type userRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type userResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Red       bool      `json:"is_chirpy_red"`
}

func dbUserToUserResponse(row *database.User) userResponse {
	return userResponse{
		row.ID.(string),
		row.CreatedAt,
		row.UpdatedAt,
		row.Email,
		row.IsChirpyRed,
	}
}

type refreshResponse struct {
	Token string `json:"token"`
}

func (ac *apiConf) doLoginUser(w http.ResponseWriter, r *http.Request) {
	var req userRequest
	if err := readJson(w, r, &req); err != nil {
		ac.clientErrorWithCause(w, r, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if err := validateEmail(req.Email); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, "invalid email")
		return
	}
	if err := validatePassword(req.Password); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, "invalid password")
		return
	}
	uRow, err := ac.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusUnauthorized, "invalid email or password")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	if !ac.passwordEncoder.Check(uRow.Pass, req.Password) {
		ac.clientError(w, r, http.StatusUnauthorized, "invalid email or password")
		return
	}
	jsonp, err := ac.addNewTokensToResponse(r.Context(), dbUserToUserResponse(&uRow))
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(*jsonp, w, http.StatusOK)
}

func (ac *apiConf) doRefresh(w http.ResponseWriter, r *http.Request, token string) {
	now := time.Now().UTC()
	_uid, err := ac.db.GetUserByRefresh(r.Context(), database.GetUserByRefreshParams{
		Token:     token,
		ExpiresAt: now,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusUnauthorized, "invalid refresh token")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	uid, ok := _uid.(string)
	if !ok {
		ac.clientError(w, r, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	accessToken, err := ac.makeJwt(uid, time.Hour)
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(refreshResponse{accessToken}, w, http.StatusOK)
}

func (ac *apiConf) doRevoke(w http.ResponseWriter, r *http.Request, token string) {
	now := time.Now().UTC()
	err := ac.db.RevokeToken(r.Context(), database.RevokeTokenParams{
		RevokedAt: sql.NullTime{Time: now, Valid: true},
		Token:     token,
	})
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
