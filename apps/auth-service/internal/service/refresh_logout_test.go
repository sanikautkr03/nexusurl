package service

import (
	"context"
	"testing"
	"time"

	"github.com/nexusurl/nexusurl/apps/auth-service/internal/dto"
)

func TestAuthService_RefreshAndLogout(t *testing.T) {
	repo := newMockUserRepo()
	refreshRepo := newMockRefreshTokenRepo()
	service := NewAuthService(repo, refreshRepo, nil, "test-secret", 15*time.Minute, 7*24*time.Hour)

	_, err := service.Register(context.Background(), dto.RegisterRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	loginResp, err := service.Login(context.Background(), dto.LoginRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	refreshResp, err := service.Refresh(context.Background(), dto.RefreshRequest{RefreshToken: loginResp.RefreshToken})
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refreshResp.AccessToken == "" || refreshResp.RefreshToken == "" {
		t.Fatal("expected new tokens on refresh")
	}

	if err := service.Logout(context.Background(), dto.LogoutRequest{RefreshToken: refreshResp.RefreshToken}); err != nil {
		t.Fatalf("logout failed: %v", err)
	}

	_, err = service.Refresh(context.Background(), dto.RefreshRequest{RefreshToken: refreshResp.RefreshToken})
	if err == nil {
		t.Fatal("expected refresh to fail after logout")
	}
}
