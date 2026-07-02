package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/dto"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/service"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/utils"
	"github.com/nexusurl/nexusurl/pkg/jwt"
	"github.com/nexusurl/nexusurl/pkg/response"
)

type mockAPIKeyRepo struct {
	keys map[string]*model.APIKey
}

func newMockAPIKeyRepo() *mockAPIKeyRepo {
	return &mockAPIKeyRepo{keys: make(map[string]*model.APIKey)}
}

func (m *mockAPIKeyRepo) Create(ctx context.Context, key *model.APIKey) error {
	m.keys[key.ID] = key
	return nil
}

func (m *mockAPIKeyRepo) Revoke(ctx context.Context, id string, userID string) error {
	for _, key := range m.keys {
		if key.ID == id && key.UserID == userID {
			key.Revoked = true
			return nil
		}
	}
	return nil
}

func (m *mockAPIKeyRepo) FindByID(ctx context.Context, id string, userID string) (*model.APIKey, error) {
	for _, key := range m.keys {
		if key.ID == id && key.UserID == userID {
			return key, nil
		}
	}
	return nil, nil
}

func (m *mockAPIKeyRepo) FindByHash(ctx context.Context, hash string) (*model.APIKey, error) {
	for _, key := range m.keys {
		if key.KeyHash == hash {
			return key, nil
		}
	}
	return nil, nil
}

func (m *mockAPIKeyRepo) FindByUserID(ctx context.Context, userID string) ([]*model.APIKey, error) {
	var list []*model.APIKey
	for _, key := range m.keys {
		if key.UserID == userID {
			list = append(list, key)
		}
	}
	return list, nil
}

func (m *mockAPIKeyRepo) UpdateKeyHash(ctx context.Context, id string, userID string, hash string) error {
	for _, key := range m.keys {
		if key.ID == id && key.UserID == userID {
			key.KeyHash = hash
			return nil
		}
	}
	return errors.New("api key not found")
}

type mockUserRepo struct {
	users map[string]*model.User
}

func (m *mockUserRepo) Create(ctx context.Context, user *model.User) error {
	if _, exists := m.users[user.Email]; exists {
		return errors.New("duplicate")
	}
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, errors.New("not found")
	}
	return user, nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*model.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) GetByEmailOrNil(ctx context.Context, email string) (*model.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *mockUserRepo) Update(ctx context.Context, user *model.User) error {
	var oldEmail string
	for email, existing := range m.users {
		if existing.ID == user.ID {
			oldEmail = email
			break
		}
	}
	if oldEmail == "" {
		return errors.New("user not found")
	}
	delete(m.users, oldEmail)
	m.users[user.Email] = user
	return nil
}

type mockRefreshTokenRepo struct {
	tokens map[string]*model.RefreshToken
}

func newMockRefreshTokenRepo() *mockRefreshTokenRepo {
	return &mockRefreshTokenRepo{tokens: make(map[string]*model.RefreshToken)}
}

func (m *mockRefreshTokenRepo) Store(ctx context.Context, token *model.RefreshToken) error {
	m.tokens[token.TokenHash] = token
	return nil
}

func (m *mockRefreshTokenRepo) FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	token, exists := m.tokens[hash]
	if !exists {
		return nil, nil
	}
	return token, nil
}

func (m *mockRefreshTokenRepo) Revoke(ctx context.Context, hash string) error {
	token, exists := m.tokens[hash]
	if !exists {
		return nil
	}
	token.Revoked = true
	return nil
}

func setupRouter(authService *service.AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterAuthRoutes(r, authService, "test-secret")
	return r
}

func TestAPIKeyVerifyRoute(t *testing.T) {
	repo := newMockAPIKeyRepo()
	apiKeyValue := "test-api-key-value"
	repo.keys["key-1"] = &model.APIKey{
		ID:        "key-1",
		UserID:    "user-1",
		KeyHash:   utils.HashAPIKey(apiKeyValue),
		Name:      "test key",
		Revoked:   false,
		CreatedAt: time.Now().Unix(),
	}

	authService := service.NewAuthService(nil, nil, repo, "test-secret", 0, 0)
	router := setupRouter(authService)

	req := httptest.NewRequest(http.MethodPost, "/apikey/verify", nil)
	req.Header.Set("X-API-Key", apiKeyValue)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var envelope response.Envelope[dto.APIKeyMetadataResponse]
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !envelope.Success {
		t.Fatalf("expected success response, got error: %+v", envelope.Error)
	}
	if envelope.Data.ID != "key-1" {
		t.Fatalf("expected api key id key-1, got %s", envelope.Data.ID)
	}
}

func TestAuthRoutes_RegisterLoginRefreshLogout(t *testing.T) {
	userRepo := &mockUserRepo{users: map[string]*model.User{}}
	refreshRepo := newMockRefreshTokenRepo()
	authService := service.NewAuthService(userRepo, refreshRepo, newMockAPIKeyRepo(), "test-secret", 15*time.Minute, 7*24*time.Hour)
	router := setupRouter(authService)

	registerBody := `{"email":"user@example.com","password":"password123"}`
	registerReq := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(registerBody))
	registerReq.Header.Set("Content-Type", "application/json")
	registerW := httptest.NewRecorder()
	router.ServeHTTP(registerW, registerReq)
	if registerW.Code != http.StatusCreated {
		t.Fatalf("expected status 201 for register, got %d", registerW.Code)
	}

	var registerEnvelope response.Envelope[dto.TokenResponse]
	if err := json.Unmarshal(registerW.Body.Bytes(), &registerEnvelope); err != nil {
		t.Fatalf("failed to parse register response: %v", err)
	}
	if !registerEnvelope.Success {
		t.Fatalf("expected register success response, got error: %+v", registerEnvelope.Error)
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(registerBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	router.ServeHTTP(loginW, loginReq)
	if loginW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for login, got %d", loginW.Code)
	}

	var loginEnvelope response.Envelope[dto.TokenResponse]
	if err := json.Unmarshal(loginW.Body.Bytes(), &loginEnvelope); err != nil {
		t.Fatalf("failed to parse login response: %v", err)
	}
	if !loginEnvelope.Success {
		t.Fatalf("expected login success response, got error: %+v", loginEnvelope.Error)
	}

	refreshBody := `{"refresh_token":"` + loginEnvelope.Data.RefreshToken + `"}`
	refreshReq := httptest.NewRequest(http.MethodPost, "/refresh", strings.NewReader(refreshBody))
	refreshReq.Header.Set("Content-Type", "application/json")
	refreshW := httptest.NewRecorder()
	router.ServeHTTP(refreshW, refreshReq)
	if refreshW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for refresh, got %d", refreshW.Code)
	}

	var refreshEnvelope response.Envelope[dto.TokenResponse]
	if err := json.Unmarshal(refreshW.Body.Bytes(), &refreshEnvelope); err != nil {
		t.Fatalf("failed to parse refresh response: %v", err)
	}
	if !refreshEnvelope.Success {
		t.Fatalf("expected refresh success response, got error: %+v", refreshEnvelope.Error)
	}

	logoutBody := `{"refresh_token":"` + refreshEnvelope.Data.RefreshToken + `"}`
	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(logoutBody))
	logoutReq.Header.Set("Content-Type", "application/json")
	logoutW := httptest.NewRecorder()
	router.ServeHTTP(logoutW, logoutReq)
	if logoutW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for logout, got %d", logoutW.Code)
	}

	var logoutEnvelope response.Envelope[map[string]any]
	if err := json.Unmarshal(logoutW.Body.Bytes(), &logoutEnvelope); err != nil {
		t.Fatalf("failed to parse logout response: %v", err)
	}
	if !logoutEnvelope.Success {
		t.Fatalf("expected logout success response, got error: %+v", logoutEnvelope.Error)
	}
}

func TestAPIKeyCRUDRoutes(t *testing.T) {
	repo := newMockAPIKeyRepo()
	userRepo := &mockUserRepo{users: map[string]*model.User{}}
	refreshRepo := newMockRefreshTokenRepo()
	user := &model.User{
		ID:             "user-1",
		Email:          "user@example.com",
		PasswordHash:   "hash",
		OrganizationID: "org-1",
		Role:           "user",
		Permissions:    []string{"read"},
	}
	userRepo.users[user.Email] = user

	authService := service.NewAuthService(userRepo, refreshRepo, repo, "test-secret", 15*time.Minute, 7*24*time.Hour)
	router := setupRouter(authService)

	// Create API key
	createBody := `{"name":"test key"}`
	createReq := httptest.NewRequest(http.MethodPost, "/apikey", strings.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+mustGenerateAccessToken(t, user.ID))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	router.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", createW.Code)
	}

	var createEnvelope response.Envelope[dto.APIKeyResponse]
	if err := json.Unmarshal(createW.Body.Bytes(), &createEnvelope); err != nil {
		t.Fatalf("failed to parse create response: %v", err)
	}
	if !createEnvelope.Success {
		t.Fatalf("expected create success response, got error: %+v", createEnvelope.Error)
	}
	if createEnvelope.Data.ID == "" || createEnvelope.Data.Key == "" {
		t.Fatal("expected api key response with id and key")
	}

	keyID := createEnvelope.Data.ID

	// List API keys
	listReq := httptest.NewRequest(http.MethodGet, "/apikey", nil)
	listReq.Header.Set("Authorization", "Bearer "+mustGenerateAccessToken(t, user.ID))
	listW := httptest.NewRecorder()
	router.ServeHTTP(listW, listReq)
	if listW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for list, got %d", listW.Code)
	}

	var listEnvelope response.Envelope[[]dto.APIKeyMetadataResponse]
	if err := json.Unmarshal(listW.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatalf("failed to parse list response: %v", err)
	}
	if !listEnvelope.Success {
		t.Fatalf("expected list success response, got error: %+v", listEnvelope.Error)
	}
	if len(listEnvelope.Data) != 1 {
		t.Fatalf("expected 1 api key, got %d", len(listEnvelope.Data))
	}

	// Rotate API key
	rotateBody := `{"key_id":"` + keyID + `"}`
	rotateReq := httptest.NewRequest(http.MethodPost, "/apikey/rotate", strings.NewReader(rotateBody))
	rotateReq.Header.Set("Authorization", "Bearer "+mustGenerateAccessToken(t, user.ID))
	rotateReq.Header.Set("Content-Type", "application/json")
	rotateW := httptest.NewRecorder()
	router.ServeHTTP(rotateW, rotateReq)
	if rotateW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for rotate, got %d", rotateW.Code)
	}

	var rotateEnvelope response.Envelope[dto.APIKeyResponse]
	if err := json.Unmarshal(rotateW.Body.Bytes(), &rotateEnvelope); err != nil {
		t.Fatalf("failed to parse rotate response: %v", err)
	}
	if !rotateEnvelope.Success {
		t.Fatalf("expected rotate success response, got error: %+v", rotateEnvelope.Error)
	}
	if rotateEnvelope.Data.Key == createEnvelope.Data.Key {
		t.Fatal("expected rotated key value to differ")
	}

	// Delete API key
	deleteBody := `{"key_id":"` + keyID + `"}`
	deleteReq := httptest.NewRequest(http.MethodDelete, "/apikey", strings.NewReader(deleteBody))
	deleteReq.Header.Set("Authorization", "Bearer "+mustGenerateAccessToken(t, user.ID))
	deleteReq.Header.Set("Content-Type", "application/json")
	deleteW := httptest.NewRecorder()
	router.ServeHTTP(deleteW, deleteReq)
	if deleteW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for delete, got %d", deleteW.Code)
	}

	var deleteEnvelope response.Envelope[map[string]any]
	if err := json.Unmarshal(deleteW.Body.Bytes(), &deleteEnvelope); err != nil {
		t.Fatalf("failed to parse delete response: %v", err)
	}
	if !deleteEnvelope.Success {
		t.Fatalf("expected delete success response, got error: %+v", deleteEnvelope.Error)
	}
}

func TestProfileRoutes(t *testing.T) {
	userRepo := &mockUserRepo{users: map[string]*model.User{}}
	user := &model.User{
		ID:             "user-1",
		Email:          "user@example.com",
		PasswordHash:   "hash",
		OrganizationID: "org-1",
		Role:           "user",
		Permissions:    []string{"read"},
	}
	userRepo.users[user.Email] = user

	authService := service.NewAuthService(userRepo, newMockRefreshTokenRepo(), newMockAPIKeyRepo(), "test-secret", 15*time.Minute, 7*24*time.Hour)
	router := setupRouter(authService)

	updateBody := `{"email":"updated@example.com"}`
	updateReq := httptest.NewRequest(http.MethodPut, "/profile", strings.NewReader(updateBody))
	updateReq.Header.Set("Authorization", "Bearer "+mustGenerateAccessToken(t, user.ID))
	updateReq.Header.Set("Content-Type", "application/json")
	updateW := httptest.NewRecorder()
	router.ServeHTTP(updateW, updateReq)
	if updateW.Code != http.StatusOK {
		t.Fatalf("expected status 200 for profile update, got %d", updateW.Code)
	}

	var updateEnvelope response.Envelope[dto.ProfileResponse]
	if err := json.Unmarshal(updateW.Body.Bytes(), &updateEnvelope); err != nil {
		t.Fatalf("failed to parse profile update response: %v", err)
	}
	if !updateEnvelope.Success {
		t.Fatalf("expected profile update success, got error: %+v", updateEnvelope.Error)
	}
	if updateEnvelope.Data.Email != "updated@example.com" {
		t.Fatalf("expected updated email, got %s", updateEnvelope.Data.Email)
	}
}

func mustGenerateAccessToken(t *testing.T, userID string) string {
	t.Helper()
	token, err := jwt.NewToken("test-secret", userID, "org-1", "user", []string{"read"}, 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}
	return token
}
