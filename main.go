package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/latestmatch", latestMatchPage)
	http.HandleFunc("/lifetimevps", lifetimeVpsPage)
	http.HandleFunc("/lifetimeplacements", lifetimePlacementsPage)
	// http.HandleFunc("/add-match", addMatchPage)

	fmt.Println("Starting Server")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// create the vps standing table
// create the placement standings table
