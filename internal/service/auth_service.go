package service

import (
	"context"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/evermind/digital-tombstone/pkg/auth"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type AuthService struct {
	userRepo   repository.UserRepo
	jwt        *auth.JWTManager
}

func NewAuthService(userRepo repository.UserRepo, jwt *auth.JWTManager) *AuthService {
	return &AuthService{userRepo: userRepo, jwt: jwt}
}

type RegisterInput struct {
	OpenID   string
	Phone    string
	Nickname string
	AvatarURL string
	Role     domain.Role
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*domain.User, string, error) {
	u := &domain.User{
		ID:        uuid.New().String(),
		OpenID:    in.OpenID,
		Phone:     in.Phone,
		Nickname:  in.Nickname,
		AvatarURL: in.AvatarURL,
		Role:      in.Role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if u.Nickname == "" {
		u.Nickname = "用户" + u.ID[:8]
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, "", err
	}
	token, err := s.jwt.Sign(u.ID, string(u.Role))
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

func (s *AuthService) LoginByOpenID(ctx context.Context, openID string) (*domain.User, string, error) {
	u, err := s.userRepo.GetByOpenID(ctx, openID)
	if err != nil {
		return nil, "", err
	}
	if u == nil {
		return nil, "", ErrNotFound
	}
	token, err := s.jwt.Sign(u.ID, string(u.Role))
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

func (s *AuthService) LoginByPhone(ctx context.Context, phone, passwordHash string) (*domain.User, string, error) {
	// 简化：仅按 OpenID 或后续扩展手机+密码
	return nil, "", ErrNotFound
}

func (s *AuthService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
