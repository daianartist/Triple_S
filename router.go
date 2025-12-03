package main

import (
	"net/http"
)

func setupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Minimal root handler for commit 1
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("triple-s server is running"))
	})

	return mux
}
