package main

import (
	"dev.null/m00shm00sh/httpd/internal/database"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/mattn/go-sqlite3"
	"net/http"
	"strings"
)

func isUniqueConstraintError(err error) bool {
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		switch sqliteErr.ExtendedCode {
		case sqlite3.ErrConstraintUnique, sqlite3.ErrConstraintPrimaryKey:
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") ||
		strings.Contains(msg, "constraint failed: unique")
}

func (ac *apiConf) registerUser() http.Handler {
	return http.HandlerFunc(ac.doRegisterUser)
}
func (ac *apiConf) modifyUser() http.Handler {
	return chain(
		http.HandlerFunc(ac.doModifyUser),
		authBearer,
		ac.authJwt,
	)
}

func (ac *apiConf) doRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req userRequest
	if err := readJson(r, &req); err != nil {
		dataError(fmt.Sprintf("Decoding json: %s", err.Error()), w, 400)
		return
	}

	uPass, err := ac.passwordEncoder.Encode(req.Password)
	if err != nil {
		dataError(fmt.Sprintf("Hashing: %s", err.Error()), w, 500)
		return
	}

	uid, err := uuid.NewV7()
	if err != nil {
		dataError(fmt.Sprintf("UUID: %s", err.Error()), w, 500)
		return
	}
	uRow, err := ac.db.CreateUser(r.Context(), database.CreateUserParams{
		uid,
		uPass,
		req.Email,
	})
	if err != nil {
		if isUniqueConstraintError(err) {
			dataError("email already exists", w, 400)
			return
		}
		dataError(fmt.Sprintf("DB: %s", err.Error()), w, 500)
		return
	}
	jsonp, err := ac.addNewTokensToResponse(r.Context(), dbUserToUserResponse(&uRow))
	if err != nil {
		dataError(err.Error(), w, 500)
		return
	}
	writeJson(*jsonp, w, 201)
}

func (ac *apiConf) doModifyUser(w http.ResponseWriter, r *http.Request) {
	_uid := r.Context().Value("Auth-User")
	if _uid == nil {
		panic("expected auth middleware to be called in chain")
	}
	uid := _uid.(string)

	var req userRequest
	if err := readJson(r, &req); err != nil {
		dataError(fmt.Sprintf("Decoding json: %s", err.Error()), w, 400)
		return
	}

	uPass, err := ac.passwordEncoder.Encode(req.Password)
	if err != nil {
		dataError(fmt.Sprintf("Hashing: %s", err.Error()), w, 500)
		return
	}
	uRow, err := ac.db.UpdateUser(r.Context(), database.UpdateUserParams{
		req.Email,
		uPass,
		uid,
	})
	if err != nil {
		if isUniqueConstraintError(err) {
			dataError("email already exists", w, 400)
			return
		}
		dataError(fmt.Sprintf("DB: %s", err.Error()), w, 500)
		return
	}
	jsonp, err := ac.addNewTokensToResponse(r.Context(), dbUserToUserResponse(&uRow))
	if err != nil {
		dataError(err.Error(), w, 500)
		return
	}
	writeJson(*jsonp, w, 200)
}
