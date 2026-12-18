package main

import (
	"fmt"
	"net/http"
	"strings"
)

type routeAuth int

const (
	authPublic routeAuth = iota
	authJWT
	authBearer
	authAPIKey
)

type routeSpec struct {
	pattern string
	handler http.Handler
	auth    routeAuth
}

func validateRouteSpecs(specs []routeSpec) error {
	seen := make(map[string]struct{}, len(specs))
	for _, spec := range specs {
		if strings.TrimSpace(spec.pattern) == "" {
			return fmt.Errorf("empty route pattern")
		}
		if _, ok := seen[spec.pattern]; ok {
			return fmt.Errorf("duplicate route pattern %q", spec.pattern)
		}
		seen[spec.pattern] = struct{}{}
		if spec.handler == nil {
			return fmt.Errorf("nil handler for route %q", spec.pattern)
		}
	}
	return nil
}

func (ac *apiConf) routeSpecs() []routeSpec {
	return []routeSpec{
		{"/app/", ac.serveStatic(), authPublic},
		{"GET /api/healthz", ac.healthz(), authPublic},
		{"POST /api/users", ac.registerUser(), authPublic},
		{"PUT /api/users", ac.modifyUser(), authJWT},
		{"POST /api/login", ac.loginUser(), authPublic},
		{"POST /api/refresh", ac.refresh(), authBearer},
		{"POST /api/revoke", ac.revoke(), authBearer},
		{"POST /api/polka/webhooks", ac.polkaWebhook(), authAPIKey},
		{"POST /api/chirps", ac.postChirp(), authJWT},
		{"GET /api/chirps", ac.getAllChirps(), authPublic},
		{"GET /api/chirps/{cid}", ac.getOneChirp(), authPublic},
		{"DELETE /api/chirps/{cid}", ac.deleteChirp(), authJWT},
		{"GET /admin/metrics", ac.metrics(), authPublic},
		{"POST /admin/reset", ac.resetDb(), authPublic},
	}
}

func (ac *apiConf) configureRoutes() (*http.ServeMux, error) {
	specs := ac.routeSpecs()
	if err := validateRouteSpecs(specs); err != nil {
		return nil, err
	}
	sm := http.NewServeMux()
	for _, spec := range specs {
		h := spec.handler
		if strings.Contains(spec.pattern, "/api/") {
			h = ac.rateLimit(h)
		}
		sm.Handle(spec.pattern, ac.withLog(h))
	}
	return sm, nil
}
