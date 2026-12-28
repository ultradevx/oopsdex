//go:build ignore

// Oopsdex example: A visitor may be able to choose which file Go opens
//
// Open this file in VS Code with the Oopsdex extension. The os.ReadFile line
// below is underlined. Move the mouse over it to read why: a name like
// "../../etc/passwd" lets a visitor read files outside the uploads folder.

package main

import (
	"log"
	"net/http"
	"os"
)

func download(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("uploads/" + r.FormValue("name"))
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
}

func main() {
	http.HandleFunc("/download", download)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
