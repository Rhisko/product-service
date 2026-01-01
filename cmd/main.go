package main

import (
	"product-service/internal"

	"github.com/gin-gonic/gin"
)

func main() {
	// INTENTIONAL: debug mode enabled via config (should be env-based in real systems)
	if internal.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	internal.RegisterRoutes(r)

	// INTENTIONAL: HTTP only (no TLS)
	_ = r.Run(":8001")
}
