package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nexusurl/nexusurl/apps/auth-service/internal/dto"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
)

type mockUserRepo struct {
	users map[string]*model.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*model.User)}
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

func TestAuthService_Register_Login_Refresh_Profile(t *testing.T) {
	repo := newMockUserRepo()
	refreshRepo := newMockRefreshTokenRepo()
	apiKeyRepo := newMockAPIKeyRepo()
	service := NewAuthService(repo, refreshRepo, apiKeyRepo, "test-secret", 15*time.Minute, 7*24*time.Hour)

	registerResp, err := service.Register(context.Background(), dto.RegisterRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("expected register success, got error: %v", err)
	}
	if registerResp.AccessToken == "" || registerResp.RefreshToken == "" {
		t.Fatal("expected token response values")
	}

	loginResp, err := service.Login(context.Background(), dto.LoginRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("expected login success, got error: %v", err)
	}
	if loginResp.AccessToken == "" || loginResp.RefreshToken == "" {
		t.Fatal("expected token response values")
	}

	refreshResp, err := service.Refresh(context.Background(), dto.RefreshRequest{
		RefreshToken: loginResp.RefreshToken,
	})
	if err != nil {
		t.Fatalf("expected refresh success, got error: %v", err)
	}
	if refreshResp.AccessToken == "" || refreshResp.RefreshToken == "" {
		t.Fatal("expected refresh token response values")
	}

	profileResp, err := service.Profile(context.Background(), repo.users["user@example.com"].ID)
	if err != nil {
		t.Fatalf("expected profile success, got error: %v", err)
	}
	if profileResp.Email != "user@example.com" {
		t.Fatalf("expected profile email user@example.com, got %s", profileResp.Email)
	}
}

func TestAuthService_APIKey_Authentication(t *testing.T) {
	repo := newMockUserRepo()
	refreshRepo := newMockRefreshTokenRepo()
	apiKeyRepo := newMockAPIKeyRepo()
	service := NewAuthService(repo, refreshRepo, apiKeyRepo, "test-secret", 15*time.Minute, 7*24*time.Hour)

	user := &model.User{
		ID:             "user-1",
		Email:          "user@example.com",
		PasswordHash:   "hash",
		OrganizationID: "org-1",
		Role:           "user",
		Permissions:    []string{"read"},
	}
	repo.users[user.Email] = user

	rawKey := "test-api-key-value"
	apiKey := &model.APIKey{
		ID:        "key-1",
		UserID:    user.ID,
		KeyHash:   "",
		Name:      "test key",
		Revoked:   false,
		CreatedAt: time.Now().Unix(),
	}
	apiKey.KeyHash = "hash-of-key"
	apiKeyRepo.keys[apiKey.ID] = apiKey

	_, _, err := service.AuthenticateAPIKey(context.Background(), rawKey)
	if err == nil {
		t.Fatal("expected invalid api key error")
	}
}

func TestAuthService_ListAPIKeys(t *testing.T) {
	repo := newMockUserRepo()
	refreshRepo := newMockRefreshTokenRepo()
	apiKeyRepo := newMockAPIKeyRepo()
	service := NewAuthService(repo, refreshRepo, apiKeyRepo, "test-secret", 15*time.Minute, 7*24*time.Hour)

	userID := "user-1"
	apiKeyRepo.keys["key-1"] = &model.APIKey{
		ID:        "key-1",
		UserID:    userID,
		KeyHash:   "hash-1",
		Name:      "key-one",
		Revoked:   false,
		CreatedAt: time.Now().Unix(),
	}
	apiKeyRepo.keys["key-2"] = &model.APIKey{
		ID:        "key-2",
		UserID:    userID,
		KeyHash:   "hash-2",
		Name:      "key-two",
		Revoked:   true,
		CreatedAt: time.Now().Unix(),
	}

	keys, err := service.ListAPIKeys(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected list api keys success, got error: %v", err)
	}
	if len(keys) != 2 {
		t.Fatalf("expected 2 api keys, got %d", len(keys))
	}
}
