package auth

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/security"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	User         *domain.User `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
}

type LoginUseCase struct {
	userRepo    domain.UserRepository
	sessionRepo domain.UserSessionRepository
}

func NewLoginUseCase(userRepo domain.UserRepository, sessionRepo domain.UserSessionRepository) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, dto LoginDTO) (*LoginResponse, error) {
	user, err := uc.userRepo.FindByEmail(ctx, dto.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(dto.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	accessToken, _, err := security.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := security.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	// Session valid for 30 days
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	session := &domain.UserSession{
		ID:           uuid.New().String(),
		UserID:       user.ID,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		CreatedAt:    time.Now(),
	}

	if err := uc.sessionRepo.Save(ctx, session); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
