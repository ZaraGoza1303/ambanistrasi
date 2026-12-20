package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.TokenResponse, error)
	Logout(ctx context.Context, req dto.RefreshTokenRequest) error
	Me(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
}

type authService struct {
	authRepo    repositories.AuthRepository
	sessionRepo repositories.SessionRepository
	jwt         *helper.JWTManager
}

func NewAuthService(
	authRepo repositories.AuthRepository,
	sessionRepo repositories.SessionRepository,
	jwtManager *helper.JWTManager,
) AuthService {
	return &authService{
		authRepo:    authRepo,
		sessionRepo: sessionRepo,
		jwt:         jwtManager,
	}
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	existsUser, err := s.authRepo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if existsUser != nil {
		correctPassword, err := helper.ComparePassword(existsUser.PasswordHash, req.Password)
		if err != nil {
			return nil, helper.Unauthorized("Email atau password salah")
		}

		if correctPassword {
			token, err := s.jwt.GenerateTokenPair(existsUser.ID, string(existsUser.Role))
			if err != nil {
				return nil, err
			}

			hashedToken := helper.HashToken(token.RefreshToken)
			err = s.sessionRepo.SaveRefreshToken(ctx, token.RefreshJTI, hashedToken, s.jwt.RefreshTTL())
			if err != nil {
				return nil, err
			}

			response := dto.LoginResponse{
				User:  *toUserResponse(existsUser),
				Token: *toTokenResponse(token),
			}

			return &response, nil
		}
	}

	return nil, helper.Unauthorized("Email atau password salah")
}

func (s *authService) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.TokenResponse, error) {
	claims, err := s.jwt.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	jti := claims.ID
	tokenExists, err := s.sessionRepo.IsRefreshTokenExists(ctx, jti)
	if err != nil {
		return nil, helper.NotFound("Token expired")
	}

	if tokenExists {
		token, err := s.jwt.GenerateTokenPair(claims.UserID, string(claims.Role))
		if err != nil {
			return nil, err
		}

		oldRefreshJTI := claims.ID
		if err := s.sessionRepo.DeleteRefreshToken(ctx, oldRefreshJTI); err != nil {
			return nil, err
		}

		newHashedToken := helper.HashToken(token.RefreshToken)
		if err := s.sessionRepo.SaveRefreshToken(ctx, token.RefreshJTI, newHashedToken, s.jwt.RefreshTTL()); err != nil {
			return nil, err
		}

		response := toTokenResponse(token)
		return response, nil
	}

	return nil, err
}

func (s *authService) Logout(ctx context.Context, req dto.RefreshTokenRequest) error {
	claims, err := s.jwt.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		return err
	}

	jti := claims.ID
	if err := s.sessionRepo.DeleteRefreshToken(ctx, jti); err != nil {
		return err
	}

	return nil
}

func (s *authService) Me(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	existsUser, err := s.authRepo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	response := toUserResponse(existsUser)
	return response, nil
}

func toTokenResponse(token *helper.TokenPair) *dto.TokenResponse {
	return &dto.TokenResponse{
		AccessToken:      token.AccessToken,
		AccessExpiresAt:  token.AccessExpiresAt,
		RefreshToken:     token.RefreshToken,
		RefreshExpiresAt: token.RefreshExpiresAt,
	}
}

func toUserResponse(user *models.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        string(user.Role),
		NIP:         user.NIP,
		Phone:       user.Phone,
		AvatarURL:   user.AvatarURL,
		IsActive:    user.IsActive,
		LastLoginAt: user.LastLoginAt,
	}
}
