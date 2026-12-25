// Package service
package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"bitswap/model"
	"bitswap/repository"
)

const (
	bcryptCost = bcrypt.DefaultCost
	jwtTTL     = 3 * time.Hour

	minNameLen = 2
	maxNameLen = 100

	minPasswordBytes = 8
	maxPasswordBytes = 72

	maxEmailLen = 128
)

var (
	ErrIncorrectPassword = errors.New("incorrect password")
	ErrInvalidName       = fmt.Errorf("name must be between %d and %d characters", minNameLen, maxNameLen)
	ErrInvalidEmail      = errors.New("invalid email address")
	ErrInvalidPassword   = fmt.Errorf("password must be between %d and %d bytes", minPasswordBytes, maxPasswordBytes)
)

type AuthService struct {
	repo      *repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(repo *repository.UserRepository, jwtSecret []byte) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	// TODO: Validation library
	if nameLen := utf8.RuneCountInString(name); nameLen < minNameLen || nameLen > maxNameLen {
		return model.User{}, ErrInvalidName
	}
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return model.User{}, ErrInvalidPassword
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > maxEmailLen {
		return model.User{}, ErrInvalidEmail
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return model.User{}, err
	}

	user := model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, &user); err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (model.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		// TODO: Compare dummy password hash?
		return model.User{}, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return model.User{}, "", ErrIncorrectPassword
	}

	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(jwtTTL).Unix(),
	})
	token, err := unsignedToken.SignedString(s.jwtSecret)
	if err != nil {
		return model.User{}, "", err
	}

	return user, token, nil
}
