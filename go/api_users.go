package main

import (
	"database/sql"
	"dev.null/m00shm00sh/httpd/internal/database"
	"errors"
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
	return ac.withJWT(ac.doModifyUser)
}

func validateUserRequest(req *userRequest) error {
	if err := validateEmail(req.Email); err != nil {
		return err
	}
	return validatePassword(req.Password)
}

func (ac *apiConf) doRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req userRequest
	if err := readJson(w, r, &req); err != nil {
		ac.clientErrorWithCause(w, r, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if err := validateUserRequest(&req); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	uPass, err := ac.passwordEncoder.Encode(req.Password)
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	uid, err := uuid.NewV7()
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	uRow, err := ac.db.CreateUser(r.Context(), database.CreateUserParams{
		ID:    uid,
		Pass:  uPass,
		Email: req.Email,
	})
	if err != nil {
		if isUniqueConstraintError(err) {
			ac.clientError(w, r, http.StatusBadRequest, "email already exists")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	jsonp, err := ac.addNewTokensToResponse(r.Context(), dbUserToUserResponse(&uRow))
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(*jsonp, w, http.StatusCreated)
}

func (ac *apiConf) doModifyUser(w http.ResponseWriter, r *http.Request, uid string) {
	var req userRequest
	if err := readJson(w, r, &req); err != nil {
		ac.clientErrorWithCause(w, r, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if err := validateUserRequest(&req); err != nil {
		ac.clientError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	uPass, err := ac.passwordEncoder.Encode(req.Password)
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	uRow, err := ac.db.UpdateUser(r.Context(), database.UpdateUserParams{
		Email: req.Email,
		Pass:  uPass,
		ID:    uid,
	})
	if err != nil {
		if isUniqueConstraintError(err) {
			ac.clientError(w, r, http.StatusBadRequest, "email already exists")
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			ac.clientError(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		ac.serverError(w, r, err)
		return
	}
	jsonp, err := ac.addNewTokensToResponse(r.Context(), dbUserToUserResponse(&uRow))
	if err != nil {
		ac.serverError(w, r, err)
		return
	}
	_ = writeJson(*jsonp, w, http.StatusOK)
}
