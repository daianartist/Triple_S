package main

import (
	"net/http"
	"triple-s/handlers"
)

func setupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Bucket operations
	mux.HandleFunc("/", handlers.ListBuckets)
	mux.HandleFunc("/bucket/", handlers.BucketRouter)

	return mux
}
