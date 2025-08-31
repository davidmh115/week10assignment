package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

// ------------------ Database Setup ------------------

func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func CreateTables(db *sql.DB) error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS movies (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT,
			year INTEGER,
			rating REAL
		);`,
		`CREATE TABLE IF NOT EXISTS genres (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			movie_id INTEGER,
			genre TEXT,
			FOREIGN KEY(movie_id) REFERENCES movies(id)
		);`,
		`CREATE TABLE IF NOT EXISTS actors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS roles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			movie_id INTEGER,
			actor_id INTEGER,
			role TEXT,
			FOREIGN KEY(movie_id) REFERENCES movies(id),
			FOREIGN KEY(actor_id) REFERENCES actors(id)
		);`,
	}

	for _, tbl := range tables {
		if _, err := db.Exec(tbl); err != nil {
			return err
		}
	}
	return nil
}

// ------------------ CSV Import Functions ------------------

func ImportMoviesCSV(db *sql.DB, filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		return err
	}

	idxName, idxYear, idxRank := -1, -1, -1
	for i, h := range headers {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "name":
			idxName = i
		case "year":
			idxYear = i
		case "rank":
			idxRank = i
		}
	}

	if idxName == -1 || idxYear == -1 || idxRank == -1 {
		return fmt.Errorf("missing required columns in movies CSV")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO movies (title, year, rating) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for {
		row, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		title := row[idxName]
		year, _ := strconv.Atoi(row[idxYear])
		rank, _ := strconv.ParseFloat(row[idxRank], 64)

		if _, err := stmt.Exec(title, year, rank); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func ImportGenresCSV(db *sql.DB, filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		return err
	}

	idxMovieID, idxGenre := -1, -1
	for i, h := range headers {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "movie_id":
			idxMovieID = i
		case "genre":
			idxGenre = i
		}
	}

	if idxMovieID == -1 || idxGenre == -1 {
		return fmt.Errorf("missing required columns in genres CSV")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO genres (movie_id, genre) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for {
		row, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		movieID, _ := strconv.Atoi(row[idxMovieID])
		genre := row[idxGenre]

		if _, err := stmt.Exec(movieID, genre); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func ImportActorsCSV(db *sql.DB, filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		return err
	}

	idxFirst, idxLast := -1, -1
	for i, h := range headers {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "first_name":
			idxFirst = i
		case "last_name":
			idxLast = i
		}
	}

	if idxFirst == -1 || idxLast == -1 {
		return fmt.Errorf("missing required columns in actors CSV")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO actors (name) VALUES (?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for {
		row, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		name := row[idxFirst] + " " + row[idxLast]

		if _, err := stmt.Exec(name); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func ImportRolesCSV(db *sql.DB, filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		return err
	}

	idxMovieID, idxActorID, idxRole := -1, -1, -1
	for i, h := range headers {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "movie_id":
			idxMovieID = i
		case "actor_id":
			idxActorID = i
		case "role":
			idxRole = i
		}
	}

	if idxMovieID == -1 || idxActorID == -1 || idxRole == -1 {
		return fmt.Errorf("missing required columns in roles CSV")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO roles (movie_id, actor_id, role) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for {
		row, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		movieID, _ := strconv.Atoi(row[idxMovieID])
		actorID, _ := strconv.Atoi(row[idxActorID])
		role := row[idxRole]

		if _, err := stmt.Exec(movieID, actorID, role); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ------------------ Query Functions ------------------

type GenreCount struct {
	Genre string
	Count int
}

func GetTopGenres(db *sql.DB, limit int) ([]GenreCount, error) {
	rows, err := db.Query(`
		SELECT genre, COUNT(*) as count
		FROM genres
		GROUP BY genre
		ORDER BY count DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []GenreCount
	for rows.Next() {
		var g GenreCount
		if err := rows.Scan(&g.Genre, &g.Count); err != nil {
			return nil, err
		}
		results = append(results, g)
	}
	return results, nil
}
