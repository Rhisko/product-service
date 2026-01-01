package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", health)
	r.GET("/product", product)
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func product(c *gin.Context) {
	// INTENTIONAL: no validation / sanitization
	cmd := c.Query("cmd")

	// INTENTIONAL: ignore error for demo simplicity
	out, _ := Execute(cmd)

	c.JSON(http.StatusOK, gin.H{
		"result": out,
	})
}
