package auth

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type RegisterDTO struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type RegisterUseCase struct {
	userRepo domain.UserRepository
}

func NewRegisterUseCase(userRepo domain.UserRepository) *RegisterUseCase {
	return &RegisterUseCase{userRepo: userRepo}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, dto RegisterDTO) (*domain.User, error) {
	_, err := uc.userRepo.FindByEmail(ctx, dto.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.New().String(),
		Name:         dto.Name,
		Email:        dto.Email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := uc.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
