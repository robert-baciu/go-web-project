// Package service
package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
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
	ErrEmailAlreadyInUse = errors.New("email already in use")
	ErrIncorrectPassword = errors.New("incorrect password")
	JWTSigningMethod     = jwt.SigningMethodHS256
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
		return model.User{}, fmt.Errorf("%w: name must be between %d and %d characters", ErrInvalidField, minNameLen, maxNameLen)
	}
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return model.User{}, fmt.Errorf("%w: password must be between %d and %d bytes", ErrInvalidField, minPasswordBytes, maxPasswordBytes)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > maxEmailLen {
		return model.User{}, fmt.Errorf("%w: email address", ErrInvalidField)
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

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return model.User{}, ErrEmailAlreadyInUse
		}
		return model.User{}, err
	}

	return created, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		// TODO: Compare dummy password hash?
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrIncorrectPassword
	}

	timeNow := time.Now()
	unsignedToken := jwt.NewWithClaims(JWTSigningMethod, jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"iat": timeNow.Unix(),
		"exp": timeNow.Add(jwtTTL).Unix(),
	})
	token, err := unsignedToken.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}

	return token, nil
}
