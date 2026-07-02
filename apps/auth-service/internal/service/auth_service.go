package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/dto"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/utils"
	"github.com/nexusurl/nexusurl/pkg/jwt"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id string) (*model.User, error)
	GetByEmailOrNil(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
}

type RefreshTokenRepository interface {
	Store(ctx context.Context, token *model.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error)
	Revoke(ctx context.Context, hash string) error
}

type APIKeyRepository interface {
	Create(ctx context.Context, key *model.APIKey) error
	Revoke(ctx context.Context, id string, userID string) error
	FindByID(ctx context.Context, id string, userID string) (*model.APIKey, error)
	FindByHash(ctx context.Context, hash string) (*model.APIKey, error)
	FindByUserID(ctx context.Context, userID string) ([]*model.APIKey, error)
	UpdateKeyHash(ctx context.Context, id string, userID string, hash string) error
}

type AuthService struct {
	repo                UserRepository
	refreshTokenRepo    RefreshTokenRepository
	apiKeyRepo          APIKeyRepository
	jwtSecret           string
	accessTokenTTL      time.Duration
	refreshTokenTTL     time.Duration
}

func NewAuthService(repo UserRepository, refreshTokenRepo RefreshTokenRepository, apiKeyRepo APIKeyRepository, jwtSecret string, accessTokenTTL, refreshTokenTTL time.Duration) *AuthService {
	return &AuthService{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
		apiKeyRepo:       apiKeyRepo,
		jwtSecret:        jwtSecret,
		accessTokenTTL:   accessTokenTTL,
		refreshTokenTTL:  refreshTokenTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, input dto.RegisterRequest) (*dto.TokenResponse, error) {
	existing, err := s.repo.GetByEmailOrNil(ctx, input.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID:             uuid.NewString(),
		Email:          input.Email,
		PasswordHash:   hash,
		OrganizationID: input.OrganizationID,
		Role:           "user",
		Permissions:    []string{"read"},
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	accessToken, err := jwt.NewToken(s.jwtSecret, user.ID, user.OrganizationID, user.Role, user.Permissions, s.accessTokenTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.NewToken(s.jwtSecret, user.ID, user.OrganizationID, user.Role, user.Permissions, s.refreshTokenTTL)
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Store(ctx, &model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: utils.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.refreshTokenTTL).Unix(),
		Revoked:   false,
	}); err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, input dto.LoginRequest) (*dto.TokenResponse, error) {
	user, err := s.repo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, err
	}

	if err := utils.ComparePassword(user.PasswordHash, input.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	accessToken, err := jwt.NewToken(s.jwtSecret, user.ID, user.OrganizationID, user.Role, user.Permissions, s.accessTokenTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.NewToken(s.jwtSecret, user.ID, user.OrganizationID, user.Role, user.Permissions, s.refreshTokenTTL)
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Store(ctx, &model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: utils.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.refreshTokenTTL).Unix(),
		Revoked:   false,
	}); err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, input dto.RefreshRequest) (*dto.TokenResponse, error) {
	claims, err := jwt.ParseToken(s.jwtSecret, input.RefreshToken)
	if err != nil {
		return nil, err
	}

	existingToken, err := s.refreshTokenRepo.FindByHash(ctx, utils.HashToken(input.RefreshToken))
	if err != nil {
		return nil, err
	}
	if existingToken == nil || existingToken.Revoked || existingToken.ExpiresAt < time.Now().Unix() {
		return nil, errors.New("invalid refresh token")
	}

	accessToken, err := jwt.NewToken(s.jwtSecret, claims.UserID, claims.OrganizationID, claims.Role, claims.Permissions, s.accessTokenTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.NewToken(s.jwtSecret, claims.UserID, claims.OrganizationID, claims.Role, claims.Permissions, s.refreshTokenTTL)
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Store(ctx, &model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    claims.UserID,
		TokenHash: utils.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.refreshTokenTTL).Unix(),
		Revoked:   false,
	}); err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, input dto.LogoutRequest) error {
	if _, err := jwt.ParseToken(s.jwtSecret, input.RefreshToken); err != nil {
		return err
	}

	tokenHash := utils.HashToken(input.RefreshToken)
	if err := s.refreshTokenRepo.Revoke(ctx, tokenHash); err != nil {
		return err
	}
	return nil
}

func (s *AuthService) CreateAPIKey(ctx context.Context, userID string, input dto.CreateAPIKeyRequest) (*dto.APIKeyResponse, error) {
	apiKeyValue, err := utils.GenerateAPIKey()
	if err != nil {
		return nil, err
	}

	key := &model.APIKey{
		ID:        uuid.NewString(),
		UserID:    userID,
		KeyHash:   utils.HashAPIKey(apiKeyValue),
		Name:      input.Name,
		Revoked:   false,
		CreatedAt: time.Now().Unix(),
	}

	if err := s.apiKeyRepo.Create(ctx, key); err != nil {
		return nil, err
	}

	return &dto.APIKeyResponse{
		ID:        key.ID,
		Key:       apiKeyValue,
		Name:      key.Name,
		CreatedAt: key.CreatedAt,
	}, nil
}

func (s *AuthService) DeleteAPIKey(ctx context.Context, userID string, input dto.DeleteAPIKeyRequest) error {
	apiKey, err := s.apiKeyRepo.FindByID(ctx, input.KeyID, userID)
	if err != nil {
		return err
	}
	if apiKey == nil {
		return errors.New("api key not found")
	}
	return s.apiKeyRepo.Revoke(ctx, input.KeyID, userID)
}

func (s *AuthService) AuthenticateAPIKey(ctx context.Context, rawKey string) (*dto.APIKeyMetadataResponse, string, error) {
	apiKey, err := s.apiKeyRepo.FindByHash(ctx, utils.HashAPIKey(rawKey))
	if err != nil {
		return nil, "", err
	}
	if apiKey == nil || apiKey.Revoked {
		return nil, "", errors.New("invalid api key")
	}

	return &dto.APIKeyMetadataResponse{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Revoked:   apiKey.Revoked,
		CreatedAt: apiKey.CreatedAt,
	}, apiKey.UserID, nil
}

func (s *AuthService) ListAPIKeys(ctx context.Context, userID string) ([]dto.APIKeyMetadataResponse, error) {
	keys, err := s.apiKeyRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	response := make([]dto.APIKeyMetadataResponse, 0, len(keys))
	for _, key := range keys {
		response = append(response, dto.APIKeyMetadataResponse{
			ID:        key.ID,
			Name:      key.Name,
			Revoked:   key.Revoked,
			CreatedAt: key.CreatedAt,
		})
	}
	return response, nil
}

func (s *AuthService) RotateAPIKey(ctx context.Context, userID string, input dto.RotateAPIKeyRequest) (*dto.APIKeyResponse, error) {
	apiKey, err := s.apiKeyRepo.FindByID(ctx, input.KeyID, userID)
	if err != nil {
		return nil, err
	}
	if apiKey == nil || apiKey.Revoked {
		return nil, errors.New("api key not found or revoked")
	}

	newKey, err := utils.GenerateAPIKey()
	if err != nil {
		return nil, err
	}
	if err := s.apiKeyRepo.UpdateKeyHash(ctx, apiKey.ID, userID, utils.HashAPIKey(newKey)); err != nil {
		return nil, err
	}

	return &dto.APIKeyResponse{
		ID:        apiKey.ID,
		Key:       newKey,
		Name:      apiKey.Name,
		CreatedAt: apiKey.CreatedAt,
	}, nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID string, input dto.ProfileUpdateRequest) (*dto.ProfileResponse, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if input.Email != "" && input.Email != user.Email {
		existing, err := s.repo.GetByEmailOrNil(ctx, input.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != user.ID {
			return nil, errors.New("email already in use")
		}
		user.Email = input.Email
	}
	if input.OrganizationID != "" {
		user.OrganizationID = input.OrganizationID
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &dto.ProfileResponse{
		ID:             user.ID,
		Email:          user.Email,
		OrganizationID: user.OrganizationID,
		Role:           user.Role,
		Permissions:    user.Permissions,
	}, nil
}

func (s *AuthService) Profile(ctx context.Context, userID string) (*dto.ProfileResponse, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dto.ProfileResponse{
		ID:             user.ID,
		Email:          user.Email,
		OrganizationID: user.OrganizationID,
		Role:           user.Role,
		Permissions:    user.Permissions,
	}, nil
}
