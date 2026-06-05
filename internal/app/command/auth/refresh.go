package auth

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/security"
	"time"
)

type RefreshTokenDTO struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
}

type RefreshTokenUseCase struct {
	sessionRepo domain.UserSessionRepository
}

func NewRefreshTokenUseCase(sessionRepo domain.UserSessionRepository) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{sessionRepo: sessionRepo}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, dto RefreshTokenDTO) (*RefreshTokenResponse, error) {
	session, err := uc.sessionRepo.FindByToken(ctx, dto.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	if time.Now().After(session.ExpiresAt) {
		_ = uc.sessionRepo.DeleteByToken(ctx, dto.RefreshToken)
		return nil, errors.New("refresh token has expired")
	}

	newAccessToken, _, err := security.GenerateAccessToken(session.UserID)
	if err != nil {
		return nil, err
	}

	return &RefreshTokenResponse{
		AccessToken: newAccessToken,
	}, nil
}
