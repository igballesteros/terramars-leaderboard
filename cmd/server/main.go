package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"terramars-leaderboard/internal/store"
	"terramars-leaderboard/internal/web"
)

func main() {
	app := web.NewServer(store.Players, store.Matches, store.Results)

	// Hosts pass the port as a bare number (e.g. "8080").
	port := cmp.Or(os.Getenv("PORT"), "8080")

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
