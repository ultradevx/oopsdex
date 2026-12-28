//go:build ignore

// Oopsdex example: A Go variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The db.QueryRowContext
// line below is underlined. Move the mouse over it to read why: an id like
// "1 OR 1=1" changes what the query does.

package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
)

var db *sql.DB

func showUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	row := db.QueryRowContext(r.Context(), "SELECT name FROM users WHERE id = "+id)
	var name string
	if err := row.Scan(&name); err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.Write([]byte(name))
}

func main() {
	var err error
	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/user", showUser)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
