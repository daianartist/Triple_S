package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"triple-s/internal/handlers"
)

const (
	defaultPort = "8080"
	defaultDir  = "./data"
)

type Config struct {
	Port string
	Dir  string
}

func main() {
	config := parseArgs()
	if config == nil {
		return
	}

	if err := os.MkdirAll(config.Dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create data directory: %v\n", err)
		os.Exit(1)
	}

	server := handlers.NewServer(config.Dir)
	addr := ":" + config.Port

	fmt.Printf("Starting triple-s server on port %s\n", config.Port)
	fmt.Printf("Data directory: %s\n", config.Dir)

	if err := http.ListenAndServe(addr, server); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to start server: %v\n", err)
		os.Exit(1)
	}
}

func parseArgs() *Config {
	helpFlag := flag.Bool("help", false, "Show help")
	portFlag := flag.String("port", defaultPort, "Port number")
	dirFlag := flag.String("dir", defaultDir, "Path to the directory")

	flag.Parse()

	if *helpFlag {
		printUsage()
		return nil
	}

	return &Config{
		Port: *portFlag,
		Dir:  *dirFlag,
	}
}

func printUsage() {
	fmt.Println("Simple Storage Service.")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("    triple-s [-port <N>] [-dir <S>]")
	fmt.Println("    triple-s --help")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("- --help     Show this screen.")
	fmt.Println("- --port N   Port number")
	fmt.Println("- --dir S    Path to the directory")
}
