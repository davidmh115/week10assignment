package main

import (
	"database/sql"
	"os"
	"strings"
	"testing"
)

// Helper function to create an in-memory DB for testing
func setupTestDB(t *testing.T) *sql.DB {
	db, err := InitDB(":memory:")
	if err != nil {
		t.Fatal("Failed to initialize DB:", err)
	}

	if err := CreateTables(db); err != nil {
		t.Fatal("Failed to create tables:", err)
	}

	return db
}

// ---------------- Test Movies CSV Import ----------------
func TestImportMoviesCSV(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Sample CSV data
	csvData := `movie_id,name,year,rank
1,Movie A,2001,8.2
2,Movie B,2005,7.5
`

	// Write to temp file
	tmpFile := "test_movies.csv"
	err := os.WriteFile(tmpFile, []byte(csvData), 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile)

	if err := ImportMoviesCSV(db, tmpFile); err != nil {
		t.Fatal(err)
	}

	// Verify rows
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM movies").Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("expected 2 movies, got %d", count)
	}
}

// ---------------- Test Genres CSV Import ----------------
func TestImportGenresCSV(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert sample movie to reference
	db.Exec("INSERT INTO movies (id, title, year, rating) VALUES (1,'Movie A',2001,8.2)")

	csvData := `movie_id,genre
1,Action
1,Sci-Fi
`
	tmpFile := "test_genres.csv"
	os.WriteFile(tmpFile, []byte(csvData), 0644)
	defer os.Remove(tmpFile)

	if err := ImportGenresCSV(db, tmpFile); err != nil {
		t.Fatal(err)
	}

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM genres").Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("expected 2 genres, got %d", count)
	}
}

// ---------------- Test Actors CSV Import ----------------
func TestImportActorsCSV(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	csvData := `actor_id,first_name,last_name,gender
1,John,Doe,M
2,Jane,Smith,F
`
	tmpFile := "test_actors.csv"
	os.WriteFile(tmpFile, []byte(csvData), 0644)
	defer os.Remove(tmpFile)

	if err := ImportActorsCSV(db, tmpFile); err != nil {
		t.Fatal(err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM actors").Scan(&count)
	if count != 2 {
		t.Errorf("expected 2 actors, got %d", count)
	}
}

// ---------------- Test Roles CSV Import ----------------
func TestImportRolesCSV(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert sample movie and actors
	db.Exec("INSERT INTO movies (id, title, year, rating) VALUES (1,'Movie A',2001,8.2)")
	db.Exec("INSERT INTO actors (id, name) VALUES (1,'John Doe')")

	csvData := `actor_id,movie_id,role
1,1,Lead
`
	tmpFile := "test_roles.csv"
	os.WriteFile(tmpFile, []byte(csvData), 0644)
	defer os.Remove(tmpFile)

	if err := ImportRolesCSV(db, tmpFile); err != nil {
		t.Fatal(err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM roles").Scan(&count)
	if count != 1 {
		t.Errorf("expected 1 role, got %d", count)
	}
}

// ---------------- Test GetTopGenres ----------------
func TestGetTopGenres(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert sample genres
	db.Exec("INSERT INTO genres (movie_id, genre) VALUES (1,'Action')")
	db.Exec("INSERT INTO genres (movie_id, genre) VALUES (2,'Action')")
	db.Exec("INSERT INTO genres (movie_id, genre) VALUES (3,'Comedy')")

	topGenres, err := GetTopGenres(db, 2)
	if err != nil {
		t.Fatal(err)
	}

	if len(topGenres) != 2 {
		t.Errorf("expected 2 top genres, got %d", len(topGenres))
	}

	if !strings.EqualFold(topGenres[0].Genre, "Action") || topGenres[0].Count != 2 {
		t.Errorf("expected top genre Action with count 2, got %v %d", topGenres[0].Genre, topGenres[0].Count)
	}
}
