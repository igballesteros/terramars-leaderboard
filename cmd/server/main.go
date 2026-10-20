package main

import (
	"cmp"
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"terramars-leaderboard/internal/store"
	"terramars-leaderboard/internal/web"
)

func main() {
	seed := flag.Bool("seed", false, "fill an empty database with the mock data, then exit")
	flag.Parse()

	dbPath := cmp.Or(os.Getenv("DB_PATH"), "leaderboard.db")

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	if *seed {
		seeded, err := st.SeedIfEmpty(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		if seeded {
			log.Printf("seeded %s with mock data", dbPath)
		} else {
			log.Printf("%s already has data, not seeding", dbPath)
		}
		return
	}

	// The admin account comes from the environment; only its hash is stored.
	adminUser := os.Getenv("ADMIN_USERNAME")
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminUser == "" || adminPass == "" {
		log.Fatal("ADMIN_USERNAME and ADMIN_PASSWORD must be set")
	}
	err = st.EnsureAdmin(context.Background(), adminUser, adminPass)
	if err != nil {
		log.Fatal(err)
	}

	app := web.NewServer(st)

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

	log.Printf("using database %s", dbPath)
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
