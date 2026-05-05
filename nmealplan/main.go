package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	_ = flag.String("db", "nmealplan.db", "Path to SQLite database file")
	addr := flag.String("addr", ":8080", "HTTP address to listen on")
	flag.Parse()

	// Ensure database directory exists
	dbDir := "data"
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Fatal(err)
	}
	dbPathFull := fmt.Sprintf("%s/%s", dbDir, "nmealplan.db")

	db, err := newSQLDB(dbPathFull)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.DB.Close()

	app := NewApp(db)
	mux := app.ServeMux()

	log.Printf("Starting server on %s", *addr)
	log.Printf("Open http://localhost%s in your browser", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
