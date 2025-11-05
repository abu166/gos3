package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"triple-s/add"
	"triple-s/internal/server"
)

func main() {
	port := flag.Int("port", 9090, "Port number to listen on")
	dir := flag.String("dir", "data", "Base directory for storage")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		add.PrintUsage()
		return
	}

	srv := server.New(*dir)

	if err := os.MkdirAll(*dir, 0o755); err != nil {
		log.Fatal("Failed to create base directory:", err)
	}

	addr := fmt.Sprintf(":%d", *port)

	go add.OpenBrowser(addr)

	log.Printf("Server starting on port %d...\n", *port)
	log.Fatal(http.ListenAndServe(addr, srv))
}
