package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/repository"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountLocked      = errors.New("account is locked")
	ErrAccountInactive    = errors.New("account is inactive")
	ErrUserNotFound       = errors.New("user not found")
	ErrPasswordMismatch   = errors.New("current password is incorrect")
)

type AuthService struct {
	userRepo        *repository.UserRepository
	jwtSecret       string
	expirationHours int
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string, expirationHours int) *AuthService {
	return &AuthService{
		userRepo:        userRepo,
		jwtSecret:       jwtSecret,
		expirationHours: expirationHours,
	}
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	if user.FailedLoginAttempts >= 5 {
		return nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		s.userRepo.IncrementFailedAttempts(ctx, user.ID)
		return nil, ErrInvalidCredentials
	}

	s.userRepo.UpdateLastLogin(ctx, user.ID)

	token, expiresAt, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}, nil
}

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		OrgID:        req.OrgID,
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: string(hash),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         req.Role,
		StoreID:      req.StoreID,
		EmployeeID:   req.EmployeeID,
		Phone:        req.Phone,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req models.ChangePasswordRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return ErrPasswordMismatch
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, userID, string(hash))
}

func (s *AuthService) UpdateRole(ctx context.Context, userID uuid.UUID, role string) error {
	return s.userRepo.UpdateRole(ctx, userID, role)
}

func (s *AuthService) ListUsers(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.User, int64, error) {
	return s.userRepo.ListByOrg(ctx, orgID, limit, offset)
}

func (s *AuthService) generateToken(user *models.User) (string, int64, error) {
	expiresAt := time.Now().Add(time.Duration(s.expirationHours) * time.Hour)

	claims := &middleware.Claims{
		UserID: user.ID,
		OrgID:  user.OrgID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "retailpos",
			Subject:   user.ID.String(),
		},
	}

	if user.StoreID != nil {
		claims.StoreID = *user.StoreID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", 0, err
	}

	return tokenStr, expiresAt.Unix(), nil
}
