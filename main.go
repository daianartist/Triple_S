package main

import (
	"flag"
	"fmt"
	"os"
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

	if err := startServer(*port, *dir); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
