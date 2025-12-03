package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"triple-s/handlers" // make sure your handlers package is correct
)

const usageText = `Simple Storage Service.

Usage:
    triple-s [-port <N>] [-dir <S>]
    triple-s --help

Options:
    --help     Show this screen.
    --port N   Port number
    --dir S    Path to the directory
`

func printUsage() {
	fmt.Print(usageText)
}

func main() {
	help := flag.Bool("help", false, "Show help")
	port := flag.Int("port", 0, "Port number")
	dir := flag.String("dir", "", "Path to the directory")

	flag.Parse()

	if *help {
		printUsage()
		return
	}

	if *port == 0 {
		fmt.Println("Error: port is required.")
		printUsage()
		os.Exit(1)
	}

	if *dir == "" {
		fmt.Println("Error: directory path is required.")
		printUsage()
		os.Exit(1)
	}

	// Ensure base directory exists
	if _, err := os.Stat(*dir); os.IsNotExist(err) {
		if err := os.MkdirAll(*dir, 0755); err != nil {
			log.Fatalf("Cannot create base directory: %v", err)
		}
	}

	// Register handlers BEFORE starting server
	http.HandleFunc("/", handlers.ListBuckets)                      // List buckets
	http.HandleFunc("/upload/", handlers.UploadObject(*dir))        // Upload objects
	http.HandleFunc("/delete/", handlers.DeleteObjectHandler(*dir)) // Delete objects

	// Start server
	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Starting server on port %d\n", *port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
