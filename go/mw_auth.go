package main

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type jwtHandler func(http.ResponseWriter, *http.Request, string)
type bearerHandler func(http.ResponseWriter, *http.Request, string)
type polkaHandler func(http.ResponseWriter, *http.Request)

func bearerToken(r *http.Request) (string, bool) {
	for _, v := range r.Header.Values("Authorization") {
		fs := strings.Fields(v)
		if len(fs) == 2 && fs[0] == "Bearer" {
			return fs[1], true
		}
	}
	return "", false
}

func apiKeyHeader(r *http.Request) (string, bool) {
	for _, v := range r.Header.Values("Authorization") {
		fs := strings.Fields(v)
		if len(fs) == 2 && fs[0] == "ApiKey" {
			return fs[1], true
		}
	}
	return "", false
}

func (ac *apiConf) verifyJWT(ctx context.Context, tokenStr string) (string, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr, &jwt.RegisteredClaims{},
		func(_ *jwt.Token) (any, error) { return ac.jwtSecret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(ac.jwtIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return "", errUnauthorized
	}
	idStr, err := token.Claims.GetSubject()
	if err != nil || idStr == "" {
		return "", errUnauthorized
	}
	if _, err := uuid.Parse(idStr); err != nil {
		return "", errUnauthorized
	}
	exists, err := ac.db.UserExists(ctx, idStr)
	if err != nil {
		return "", err
	}
	if exists != 1 {
		return "", errUnauthorized
	}
	return idStr, nil
}

var errUnauthorized = &apiError{message: "unauthorized"}

type apiError struct {
	message string
}

func (e *apiError) Error() string {
	return e.message
}

func (ac *apiConf) withJWT(h jwtHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr, ok := bearerToken(r)
		if !ok {
			ac.clientError(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		user, err := ac.verifyJWT(r.Context(), tokenStr)
		if err != nil {
			ac.writeAPIError(w, r, http.StatusUnauthorized, "unauthorized", err)
			return
		}
		h(w, r, user)
	})
}

func (ac *apiConf) withBearerToken(h bearerHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			ac.clientError(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		h(w, r, token)
	})
}

func (ac *apiConf) withPolka(h polkaHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, ok := apiKeyHeader(r)
		if !ok || subtle.ConstantTimeCompare([]byte(key), []byte(ac.polka)) != 1 {
			ac.clientError(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		h(w, r)
	})
}
