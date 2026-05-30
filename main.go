package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := flag.String("port", "9481", "Server port")
	flag.Parse()

	dbPath := "leathercraft.db"

	err := InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: ", err)
	}
	defer DB.Close()

	SetupRoutes()

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	log.Printf("Server starting on port %s...", *port)
	log.Printf("Database: %s", dbPath)
	log.Printf("Open http://localhost:%s to view the application", *port)

	err = http.ListenAndServe(fmt.Sprintf(":%s", *port), nil)
	if err != nil {
		log.Fatalf("Server error: ", err)
		os.Exit(1)
	}
}
