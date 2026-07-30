package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Hello() gin.HandlerFunc {
	return func(c *gin.Context) {
		message := "Hello, world!"
		if claims, ok := c.Get("claims"); ok {
			m := claims.(map[string]any)
			if sub, ok := m["sub"].(string); ok {
				message = "Hello, " + sub + "!"
			}
		}
		c.JSON(http.StatusOK, gin.H{"message": message})
	}
}
