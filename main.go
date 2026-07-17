package main

import (
	"net/http"
	"os/exec"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Intentionally vulnerable: user-controlled host flows into a shell.
	r.GET("/ping", func(c *gin.Context) {
		host := c.Query("host")
		out, _ := exec.Command("sh", "-c", "ping -c 1 "+host).CombinedOutput()
		c.String(http.StatusOK, string(out))
	})

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "dogfood-go: intentionally vulnerable sample app")
	})

	r.Run(":8080")
}
