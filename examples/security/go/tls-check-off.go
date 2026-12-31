//go:build ignore

// Oopsdex example: Go doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The InsecureSkipVerify
// line below is underlined. Move the mouse over it to read why: anyone on the
// network can pretend to be the server and read or change the data.
// With "Fix it" (Ctrl+. or Cmd+. on a Mac), Oopsdex changes true to false.

package main

import (
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	resp, err := client.Get("https://api.example.com/status")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	io.Copy(os.Stdout, resp.Body)
}
