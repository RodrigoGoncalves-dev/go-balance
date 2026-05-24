package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "3001"
	}
	addr := ":" + strings.TrimPrefix(port, ":")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hi, server in PORT: %s", port)
	})

	log.Printf("Server run in PORT: %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
