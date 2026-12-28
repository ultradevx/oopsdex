//go:build ignore

// Oopsdex example: Go prints a variable as HTML without escaping it (XSS)
//
// Open this file in VS Code with the Oopsdex extension. The template.HTML line
// below is underlined. Move the mouse over it to read why: a comment with a
// <script> tag would run in the browser of every visitor.

package main

import (
	"html/template"
	"log"
	"net/http"
)

var page = template.Must(template.New("page").Parse(`<p>{{.Body}}</p>`))

type pageData struct {
	Body template.HTML
}

func preview(w http.ResponseWriter, r *http.Request) {
	comment := r.FormValue("comment")
	var data pageData
	data.Body = template.HTML(comment)
	page.Execute(w, data)
}

func main() {
	http.HandleFunc("/preview", preview)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
