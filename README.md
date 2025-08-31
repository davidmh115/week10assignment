# Overview

This project demonstrates how to use Go with a cgo-free SQLite database to create a personal movie database. The database is populated from the Northwestern University IMDb archive which includes movies from 2000 and later. 

The application reads CSV files for:

- Movies (movies2000After.csv)

- Genres (genres2000After.csv)

- Actors (actors2000After.csv)

- Roles (roles2000After.csv)

It creates relational tables, populates the database, and performs queries such as identifying the top movie genres.

# How to Run the Program 

bash
git clone <https://github.com/davidmh115/week10assignment>.git
cd "Week 10 Assignment"

go run .


The program will create movies.db if it does not exist, create tables, import all 4 CSV files, and print the top 5 movie genres. Here were my results. 

Top Genres:
Drama (13494 movies)
Comedy (9786 movies)
Short (6165 movies)
Thriller (3822 movies)
Romance (3690 movies)

# Testing 

Unit tests are included in db_test.go. To run tests:

bash 
go test -v

The tests cover CSV import functions, sample queries (top genres), and schema verification. 

Here are my test results: 

=== RUN   TestImportMoviesCSV
--- PASS: TestImportMoviesCSV (0.01s)
=== RUN   TestImportGenresCSV
--- PASS: TestImportGenresCSV (0.01s)
=== RUN   TestImportActorsCSV
--- PASS: TestImportActorsCSV (0.01s)
=== RUN   TestImportRolesCSV
--- PASS: TestImportRolesCSV (0.01s)
=== RUN   TestGetTopGenres
--- PASS: TestGetTopGenres (0.00s)
PASS
ok      week10assignment        1.250s

# Future Enhancements

The database could be extended with a table for your personal collection:

| Column           | Type                | Description                  |
| ---------------- | ------------------- | ---------------------------- |
| id               | INTEGER PRIMARY KEY | Unique entry                 |
| movie_id         | INTEGER             | Foreign key to `movies.id`   |
| location         | TEXT                | Physical or digital location |
| personal_rating  | REAL                | Your rating of the movie     |

This would allow you to track which movies you own, query for personal favorites, and see which genres you own the most. 

## Plans for a Go Movie Application

A full application could:

- Allow search by title, genre, or actor

- Track personal watchlists and ratings

- Recommend movies based on top genres or ratings

- Visualize statistics (genre distribution, rating trends)

## Possible Database Enhancements

- Add directors, studios, or release countries

- Include user reviews

- Implement JOIN queries for actor-film relationships

- Add indexes for faster queries on frequently searched columns

# Advantages over IMDb alone:

- Personalized watch history

- Integration with a physical/digital library

- Custom ratings and notes

- Offline usage without relying on IMDb

- Enhanced Query and Analysis Capabilities

# GenAI Tools

ChatGPT was used to help generate some Go code for CSV imports with transactions and database queries. 

My original code was running very slow so I used ChatGPT to help with the CSV import functions. It was suggested to use transactions which significantly improved the program’s speed and efficiency when loading the large datasets. 