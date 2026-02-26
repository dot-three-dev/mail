package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/dot-three-dev/mail/services/auth-service/internal/repository"
	"github.com/dot-three-dev/mail/shared/config"
	"github.com/dot-three-dev/mail/shared/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists         = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrTokenExpired       = errors.New("token expired")
	ErrInvalidToken       = errors.New("invalid token")
	ErrWeakPassword       = errors.New("password does not meet requirements")
	Err2FAEnabled         = errors.New("2FA is already enabled")
	Err2FANotEnabled      = errors.New("2FA is not enabled")
	ErrInvalid2FACode     = errors.New("invalid 2FA code")
)

type AuthService struct {
	userRepo         *repository.UserRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	apiKeyRepo       *repository.APIKeyRepository
	config           *config.Config
}

type UserClaims struct {
	UserID       string   `json:"user_id"`
	Email        string   `json:"email"`
	Role         string   `json:"role"`
	TenantID     string   `json:"tenant_id"`
	Permissions  []string `json:"permissions"`
	IsSuperAdmin bool     `json:"is_super_admin"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	User         *User  `json:"user"`
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Role         string    `json:"role"`
	TenantID     string    `json:"tenant_id"`
	IsActive     bool      `json:"is_active"`
	IsSuperAdmin bool      `json:"is_super_admin"`
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func NewAuthService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	apiKeyRepo *repository.APIKeyRepository,
	cfg *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		apiKeyRepo:       apiKeyRepo,
		config:           cfg,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, firstName, lastName string) (*RegisterResponse, error) {
	if err := s.validatePassword(password); err != nil {
		return nil, err
	}

	existing, _ := s.userRepo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, ErrUserExists
	}

	hashedPassword, err := s.hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           generateID(),
		Email:        email,
		PasswordHash: hashedPassword,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         string(models.RoleClientAdmin),
		TenantID:     generateID(),
		IsActive:     true,
		IsSuperAdmin: false,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.generateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &RegisterResponse{
		User:         toUser(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.config.Security.JWT.AccessExpiry,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrInvalidCredentials
	}

	if !s.verifyPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	s.userRepo.UpdateLastLogin(ctx, user.ID, time.Now().UTC())

	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.generateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.config.Security.JWT.AccessExpiry,
		User:         toUser(user),
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	token, err := s.validateRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, ErrInvalidToken
	}

	storedToken, err := s.refreshTokenRepo.GetByToken(ctx, refreshToken)
	if err != nil || storedToken.RevokedAt != nil {
		return nil, ErrInvalidToken
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || !user.IsActive {
		return nil, ErrUserNotFound
	}

	s.refreshTokenRepo.Revoke(ctx, refreshToken)

	newAccessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := s.generateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    s.config.Security.JWT.AccessExpiry,
		User:         toUser(user),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) {
	if token != "" {
		s.refreshTokenRepo.RevokeByToken(ctx, token)
	}
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil
	}

	resetToken := generateID()
	expiresAt := time.Now().Add(1 * time.Hour)

	return s.userRepo.SetPasswordResetToken(ctx, user.ID, resetToken, expiresAt)
}

func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if err := s.validatePassword(newPassword); err != nil {
		return err
	}

	user, err := s.userRepo.GetByPasswordResetToken(ctx, token)
	if err != nil {
		return ErrInvalidToken
	}

	hashedPassword, err := s.hashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, user.ID, hashedPassword)
}

func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	return s.userRepo.MarkEmailVerified(ctx, token)
}

func (s *AuthService) Me(ctx context.Context, userID string) (*User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return toUser(user), nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID, firstName, lastName string) (*User, error) {
	user, err := s.userRepo.Update(ctx, userID, firstName, lastName)
	if err != nil {
		return nil, err
	}
	return toUser(user), nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	if err := s.validatePassword(newPassword); err != nil {
		return err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !s.verifyPassword(oldPassword, user.PasswordHash) {
		return ErrInvalidCredentials
	}

	hashedPassword, err := s.hashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, userID, hashedPassword)
}

func (s *AuthService) Enable2FA(ctx context.Context, userID string) (string, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", err
	}

	if user.TwoFactorEnabled {
		return "", Err2FAEnabled
	}

	secret := generateID()
	if err := s.userRepo.Enable2FA(ctx, userID, secret); err != nil {
		return "", err
	}

	return secret, nil
}

func (s *AuthService) Disable2FA(ctx context.Context, userID, code string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !user.TwoFactorEnabled {
		return Err2FANotEnabled
	}

	return s.userRepo.Disable2FA(ctx, userID)
}

func (s *AuthService) ListAPIKeys(ctx context.Context, userID string) ([]*models.APIKey, error) {
	return s.apiKeyRepo.GetByUserID(ctx, userID)
}

func (s *AuthService) CreateAPIKey(ctx context.Context, userID, tenantID, name string, permissions []string, rateLimit, expiresIn int) (*models.APIKey, error) {
	key := generateID()
	keyHash := sha256.Sum256([]byte(key))
	keyHashStr := hex.EncodeToString(keyHash[:])

	apiKey := &models.APIKey{
		ID:          generateID(),
		Name:        name,
		Key:         keyHashStr,
		UserID:      userID,
		TenantID:    tenantID,
		Permissions: permissions,
		RateLimit:   rateLimit,
		IsActive:    true,
		CreatedAt:   time.Now().UTC(),
	}

	if expiresIn > 0 {
		expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Hour)
		apiKey.ExpiresAt = &expiresAt
	}

	if err := s.apiKeyRepo.Create(ctx, apiKey); err != nil {
		return nil, err
	}

	apiKey.Key = key
	return apiKey, nil
}

func (s *AuthService) RevokeAPIKey(ctx context.Context, userID, keyID string) error {
	return s.apiKeyRepo.Revoke(ctx, keyID, userID)
}

func (s *AuthService) ValidateToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.Security.JWT.Secret), nil
	})

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	userClaims := &UserClaims{
		UserID:       claims["sub"].(string),
		Email:        claims["email"].(string),
		Role:         claims["role"].(string),
		TenantID:     claims["tenant_id"].(string),
		IsSuperAdmin: claims["is_super_admin"].(bool),
	}

	if perms, ok := claims["permissions"].([]interface{}); ok {
		for _, p := range perms {
			if pStr, ok := p.(string); ok {
				userClaims.Permissions = append(userClaims.Permissions, pStr)
			}
		}
	}

	return userClaims, nil
}

func (s *AuthService) generateAccessToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":            user.ID,
		"email":          user.Email,
		"role":           user.Role,
		"tenant_id":      user.TenantID,
		"is_super_admin": user.IsSuperAdmin,
		"permissions":    models.Role(user.Role).Permissions(),
		"exp":            time.Now().Add(time.Duration(s.config.Security.JWT.AccessExpiry) * time.Second).Unix(),
		"iat":            time.Now().Unix(),
		"iss":            s.config.Security.JWT.Issuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Security.JWT.Secret))
}

func (s *AuthService) generateRefreshToken(ctx context.Context, userID string) (string, error) {
	token := generateID()
	expiresAt := time.Now().Add(time.Duration(s.config.Security.JWT.RefreshExpiry) * time.Second)

	refreshToken := &models.RefreshToken{
		ID:        generateID(),
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.refreshTokenRepo.Create(ctx, refreshToken); err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) validateRefreshToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.Security.JWT.Secret), nil
	})
}

func (s *AuthService) hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	cfg := s.config.Security.Password
	hash := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(cfg.Iterations),
		uint32(cfg.Memory),
		uint8(cfg.Parallelism),
		32,
	)

	encoded := base64.RawStdEncoding.EncodeToString(salt) + ":" + base64.RawStdEncoding.EncodeToString(hash)
	return encoded, nil
}

func (s *AuthService) verifyPassword(password, hash string) bool {
	cfg := s.config.Security.Password

	parts := func(s string) (string, string) {
		for i := 0; i < len(s); i++ {
			if s[i] == ':' {
				return s[:i], s[i+1:]
			}
		}
		return "", s
	}

	saltStr, hashStr := parts(hash)
	salt, _ := base64.RawStdEncoding.DecodeString(saltStr)
	storedHash, _ := base64.RawStdEncoding.DecodeString(hashStr)

	computedHash := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(cfg.Iterations),
		uint32(cfg.Memory),
		uint8(cfg.Parallelism),
		32,
	)

	return string(computedHash) == string(storedHash)
}

func (s *AuthService) validatePassword(password string) error {
	cfg := s.config.Security.Password

	if len(password) < cfg.MinLength {
		return ErrWeakPassword
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasNumber = true
		case c < 127 && (c < 'A' || (c > 'Z' && c < 'a') || c > 'z'):
			hasSpecial = true
		}
	}

	if cfg.RequireUpper && !hasUpper {
		return ErrWeakPassword
	}
	if cfg.RequireLower && !hasLower {
		return ErrWeakPassword
	}
	if cfg.RequireNumber && !hasNumber {
		return ErrWeakPassword
	}
	if cfg.RequireSpecial && !hasSpecial {
		return ErrWeakPassword
	}

	return nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func toUser(u *models.User) *User {
	return &User{
		ID:           u.ID,
		Email:        u.Email,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		Role:         u.Role,
		TenantID:     u.TenantID,
		IsActive:     u.IsActive,
		IsSuperAdmin: u.IsSuperAdmin,
		CreatedAt:    u.CreatedAt,
	}
}
