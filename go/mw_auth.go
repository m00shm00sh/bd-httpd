package main

import (
	"context"
	"crypto/subtle"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"net/http"
	"strings"
)

// authentication middleware:
// authApiKey injects Auth-ApiKey into context if an 'Authorization: ApiKey <...>' header exists
// authBearer inject Auth-Bearer into context if an 'Authorization: Bearer <..." header exists
// (*apiConf).authJwt expects Auth-Bearer in context and injects an Auth-User if the jwt decode is successful
// (*apiConf).authPolka expects Auth-ApiKeyr in context and injects an Auth-Polka if the apikey is valid

func authApikey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vs := r.Header.Values("Authorization")
		var apikey string
		for _, v := range vs {
			fs := strings.Fields(v)
			if len(fs) == 2 && fs[0] == "ApiKey" {
				apikey = fs[1]
				break
			}
		}
		if apikey == "" {
			w.WriteHeader(401)
			w.Write([]byte("no Authorization: ApiKey"))
			return
		}

		ctx := context.WithValue(r.Context(), "Auth-ApiKey", apikey)
		newRequest := r.WithContext(ctx)
		next.ServeHTTP(w, newRequest)
	})
}

func authBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vs := r.Header.Values("Authorization")
		var bearer string
		for _, v := range vs {
			fs := strings.Fields(v)
			if len(fs) == 2 && fs[0] == "Bearer" {
				bearer = fs[1]
				break
			}
		}
		if bearer == "" {
			w.WriteHeader(401)
			w.Write([]byte("no Authorization: Bearer"))
			return
		}

		ctx := context.WithValue(r.Context(), "Auth-Bearer", bearer)
		newRequest := r.WithContext(ctx)
		next.ServeHTTP(w, newRequest)
	})
}

func (ac *apiConf) authJwt(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr, ok := r.Context().Value("Auth-Bearer").(string)
		if !ok {
			w.WriteHeader(401)
			w.Write([]byte("missing bearer token"))
			return
		}
		token, err := jwt.ParseWithClaims(
			tokenStr, &jwt.RegisteredClaims{},
			func(_ *jwt.Token) (any, error) { return ac.jwtSecret, nil },
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(ac.jwtIssuer),
			jwt.WithExpirationRequired(),
		)
		if err != nil || !token.Valid {
			w.WriteHeader(401)
			w.Write([]byte("bad token"))
			return
		}
		idStr, err := token.Claims.GetSubject()
		if err != nil || idStr == "" {
			w.WriteHeader(401)
			w.Write([]byte("invalid user"))
			return
		}
		if _, err := uuid.Parse(idStr); err != nil {
			w.WriteHeader(401)
			w.Write([]byte("invalid user"))
			return
		}
		exists, err := ac.db.UserExists(r.Context(), idStr)
		if err != nil || exists != 1 {
			w.WriteHeader(401)
			w.Write([]byte("invalid user"))
			return
		}
		ctx := context.WithValue(r.Context(), "Auth-User", idStr)
		newRequest := r.WithContext(ctx)
		next.ServeHTTP(w, newRequest)
	})
}

func (ac *apiConf) authPolka(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := r.Context().Value("Auth-ApiKey").(string)
		if !ok {
			w.WriteHeader(401)
			w.Write([]byte("missing api-key"))
			return
		}
		if subtle.ConstantTimeCompare([]byte(token), []byte(ac.polka)) != 1 {
			w.WriteHeader(401)
			w.Write([]byte("invalid api-key"))
			return
		}
		ctx := context.WithValue(r.Context(), "Auth-Polka", 1)
		newRequest := r.WithContext(ctx)
		next.ServeHTTP(w, newRequest)
	})
}
