//go:build ignore

// Oopsdex example: A Go variable is put into a shell command (Echo)
//
// Open this file in VS Code with the Oopsdex extension. The exec.Command line
// below is underlined. Move the mouse over it to read why:
// a host like "example.com; rm -rf ~" makes the shell run a second command.

package main

import (
	"net/http"
	"os/exec"

	"github.com/labstack/echo/v4"
)

func ping(c echo.Context) error {
	host := c.QueryParam("host")
	out, err := exec.Command("sh", "-c", "ping -c 1 "+host).CombinedOutput()
	if err != nil {
		return c.String(http.StatusBadGateway, "ping failed")
	}
	return c.String(http.StatusOK, string(out))
}
