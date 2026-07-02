package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexusurl/nexusurl/pkg/response"
)

type apiKeyVerifyResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]any        `json:"data,omitempty"`
	Error   *response.ErrorPayload `json:"error,omitempty"`
}

func AuthServiceAPIKey(authServiceURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing api key header", ""))
			return
		}

		verifyURL := strings.TrimRight(authServiceURL, "/") + "/apikey/verify"
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, verifyURL, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.ErrorResponse("INTERNAL_ERROR", "failed to create verify request", ""))
			return
		}
		req.Header.Set("X-API-Key", apiKey)

		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid api key", ""))
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid api key", ""))
			return
		}

		var body apiKeyVerifyResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid api key", ""))
			return
		}

		c.Set("api_key_meta", body.Data)
		c.Next()
	}
}
