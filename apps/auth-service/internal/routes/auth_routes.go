package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/dto"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/service"
	"github.com/nexusurl/nexusurl/pkg/jwt"
	"github.com/nexusurl/nexusurl/pkg/middleware"
	"github.com/nexusurl/nexusurl/pkg/response"
	"github.com/nexusurl/nexusurl/pkg/validator"
)

func RegisterAuthRoutes(router *gin.Engine, authService *service.AuthService, jwtSecret string) {
	router.POST("/register", func(c *gin.Context) {
		var input dto.RegisterRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		tokenResponse, err := authService.Register(c.Request.Context(), input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, response.ErrorResponse("AUTHENTICATION_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusCreated, response.SuccessResponse(tokenResponse))
	})

	router.POST("/login", func(c *gin.Context) {
		var input dto.LoginRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		tokenResponse, err := authService.Login(c.Request.Context(), input)
		if err != nil {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid credentials", ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(tokenResponse))
	})

	router.POST("/refresh", func(c *gin.Context) {
		var input dto.RefreshRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		tokenResponse, err := authService.Refresh(c.Request.Context(), input)
		if err != nil {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid refresh token", ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(tokenResponse))
	})

	router.POST("/logout", func(c *gin.Context) {
		var input dto.LogoutRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		if err := authService.Logout(c.Request.Context(), input); err != nil {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid refresh token", ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(gin.H{"message": "logged out"}))
	})

	verifier := func(c *gin.Context, rawKey string) (any, error) {
		meta, _, err := authService.AuthenticateAPIKey(c.Request.Context(), rawKey)
		return meta, err
	}

	router.POST("/apikey/verify", middleware.APIKey(verifier), func(c *gin.Context) {
		meta, ok := c.Get("api_key_meta")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid api key", ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(meta))
	})

	authGroup := router.Group("/")
	authGroup.Use(func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing authorization header", ""))
			return
		}
		tokenString := auth
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}
		claims, err := jwt.ParseToken(jwtSecret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "invalid token", ""))
			return
		}
		c.Set("user_id", claims.UserID)
		c.Next()
	})

	authGroup.POST("/apikey", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		var input dto.CreateAPIKeyRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		keyResponse, err := authService.CreateAPIKey(c.Request.Context(), userID.(string), input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, response.ErrorResponse("INTERNAL_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusCreated, response.SuccessResponse(keyResponse))
	})

	authGroup.DELETE("/apikey", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		var input dto.DeleteAPIKeyRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		if err := authService.DeleteAPIKey(c.Request.Context(), userID.(string), input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(gin.H{"message": "api key deleted"}))
	})

	authGroup.POST("/apikey/rotate", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		var input dto.RotateAPIKeyRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		keyResponse, err := authService.RotateAPIKey(c.Request.Context(), userID.(string), input)
		if err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(keyResponse))
	})

	authGroup.GET("/apikey", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		keys, err := authService.ListAPIKeys(c.Request.Context(), userID.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, response.ErrorResponse("INTERNAL_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(keys))
	})

	authGroup.GET("/profile", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		profile, err := authService.Profile(c.Request.Context(), userID.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, response.ErrorResponse("INTERNAL_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(profile))
	})

	authGroup.PUT("/profile", func(c *gin.Context) {
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse("AUTHENTICATION_ERROR", "missing auth context", ""))
			return
		}

		var input dto.ProfileUpdateRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", "invalid request body", ""))
			return
		}
		if err := validator.Validate(input); err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}

		profile, err := authService.UpdateProfile(c.Request.Context(), userID.(string), input)
		if err != nil {
			c.JSON(http.StatusBadRequest, response.ErrorResponse("VALIDATION_ERROR", err.Error(), ""))
			return
		}
		c.JSON(http.StatusOK, response.SuccessResponse(profile))
	})
}
