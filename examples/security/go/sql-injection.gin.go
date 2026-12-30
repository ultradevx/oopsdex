//go:build ignore

// Oopsdex example: A Go variable is put directly into an SQL query (Gin)
//
// Open this file in VS Code with the Oopsdex extension. The db.Query line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes the query and returns every user.

package main

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func findUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Query("name")
		rows, err := db.Query("SELECT id FROM users WHERE name = '" + name + "'")
		if err != nil {
			c.Status(500)
			return
		}
		defer rows.Close()
		c.Status(200)
	}
}
