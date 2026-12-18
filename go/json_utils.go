package main

import (
	"encoding/json"
	"net/http"
)

const maxRequestBodyBytes = 1 << 20

func readJson(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(v)
}

func writeJson(v any, w http.ResponseWriter, rc int) error {
	ret, err := json.Marshal(v)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}`))
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(rc)
	_, err = w.Write(ret)
	return err
}
