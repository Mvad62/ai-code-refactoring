package main

import (
	"log"
	"net/http"
	"os"

	"demo-user-api/handlers"
	"demo-user-api/store"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "test.db"
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	st, err := store.New(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	mux := http.NewServeMux()
	api := &handlers.API{Store: st}
	api.Register(mux)

	log.Printf("demo-user-api listening on %s (db=%s)", addr, dbPath)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
