package main

import (
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := InitDB("movies.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create tables
	if err := CreateTables(db); err != nil {
		log.Fatal(err)
	}

	// Import CSVs with transactions
	if err := ImportMoviesCSV(db, "aan520_w5a_movies2000After.csv"); err != nil {
		log.Fatal(err)
	}
	if err := ImportGenresCSV(db, "aan520_w5a_genres2000After.csv"); err != nil {
		log.Fatal(err)
	}
	if err := ImportActorsCSV(db, "aan520_w5a_actors2000After.csv"); err != nil {
		log.Fatal(err)
	}
	if err := ImportRolesCSV(db, "aan520_w5a_roles2000After.csv"); err != nil {
		log.Fatal(err)
	}

	// Demo query: top 5 genres
	topGenres, err := GetTopGenres(db, 5)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("🎬 Top Genres:")
	for _, g := range topGenres {
		fmt.Printf("%s (%d movies)\n", g.Genre, g.Count)
	}
}
