//go:build ignore

// Oopsdex example: A Go variable is put into a shell command
//
// Open this file in VS Code with the Oopsdex extension. The exec.Command line
// below is underlined. Move the mouse over it to read why: a host like
// "example.com; rm -rf ~" makes the shell run a second command.

package main

import (
	"log"
	"net/http"
	"os/exec"
)

func ping(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	host := r.URL.Query().Get("host")
	cmd := exec.CommandContext(ctx, "bash", "-c", "ping -c 1 "+host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		http.Error(w, "ping failed", http.StatusBadGateway)
		return
	}
	w.Write(out)
}

func main() {
	http.HandleFunc("/ping", ping)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
