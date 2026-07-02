package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIKeyVerifier func(c *gin.Context, key string) (any, error)

func APIKey(verifier APIKeyVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing api key header"})
			return
		}

		meta, err := verifier(c, apiKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid api key"})
			return
		}

		c.Set("api_key", apiKey)
		c.Set("api_key_meta", meta)
		c.Next()
	}
}
