package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"time"
)

const defaultTokenExpiry = 24 * time.Hour

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrMissingFields      = errors.New("missing required fields")
)

// AuthService provides authentication operations including registration,
// login, and token validation.
type AuthService struct {
	store     UserStore
	jwtSecret string
}

// NewAuthService creates a new AuthService with the given store and secret.
func NewAuthService(store UserStore, jwtSecret string) *AuthService {
	return &AuthService{
		store:     store,
		jwtSecret: jwtSecret,
	}
}

// Register creates a new user account and returns a JWT token.
func (s *AuthService) Register(req RegisterRequest) (*LoginResponse, error) {
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, ErrMissingFields
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	role := req.Role
	if role == "" {
		role = RoleUser
	}

	user := &User{
		ID:           generateID(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         role,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.store.CreateUser(user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	token, err := GenerateToken(user.ID, user.Username, user.Role, s.jwtSecret, defaultTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &LoginResponse{
		Token:     token,
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		ExpiresAt: time.Now().Add(defaultTokenExpiry).Unix(),
	}, nil
}

// Login authenticates a user by username and password, returning a JWT token.
func (s *AuthService) Login(username, password string) (*LoginResponse, error) {
	if username == "" || password == "" {
		return nil, ErrMissingFields
	}

	user, err := s.store.GetUserByUsername(username)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := GenerateToken(user.ID, user.Username, user.Role, s.jwtSecret, defaultTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &LoginResponse{
		Token:     token,
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		ExpiresAt: time.Now().Add(defaultTokenExpiry).Unix(),
	}, nil
}

// ValidateTokenClaims validates a JWT token and returns its claims.
func (s *AuthService) ValidateTokenClaims(token string) (*Claims, error) {
	return ValidateToken(token, s.jwtSecret)
}

// generateID produces a random UUID-like identifier.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	// Set version 4 and variant bits per RFC 4122.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
