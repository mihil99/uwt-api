package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/c2h5oh/hide"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
)

type authService struct {
	repo domain.AuthRepository
}

func NewAuthService(repo domain.AuthRepository) domain.AuthService {
	return &authService{
		repo: repo,
	}
}

func (s *authService) Register(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserCreateResponse, error) {
	user := domain.User{
		Email:    &userCreate.Email,
		AuthType: domain.AuthTypeBasic,
	}
	hashedPassword, err := hashPassword(userCreate.Password)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = &hashedPassword
	if err := s.repo.CreateUser(ctx, &user); err != nil {
		return nil, err
	}
	return &domain.UserCreateResponse{
		Success: true,
		Message: "User created successfully",
	}, nil
}

func (s *authService) Login(ctx context.Context, userLogin *domain.UserLogin) (*domain.AuthResponse, error) {
	passwordHash, id, err := s.repo.GetPasswordHashAndIdByEmail(ctx, userLogin.Email)
	if err != nil {
		return nil, err
	}
	match, err := argon2id.ComparePasswordAndHash(userLogin.Password, *passwordHash)
	if err != nil {
		return nil, err
	}
	if match {
		token, refreshToken := issueTokens(*id)
		hashed_refresh_token := hashToken(refreshToken)
		fmt.Println(refreshToken)
		fmt.Println(hashed_refresh_token)
		if err != nil {
			return nil, err
		}
		err = s.repo.StoreRefreshTokenHash(ctx, *id, hashed_refresh_token)
		if err != nil {
			return nil, err
		}
		return &domain.AuthResponse{
			Success:      true,
			Token:        &token,
			RefreshToken: &refreshToken,
		}, nil
	}
	return &domain.AuthResponse{
		Success: false,
	}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domain.AuthResponse, error) {
	refreshTokenHash := hashToken(refreshToken)
	fmt.Println(refreshToken)
	fmt.Println(refreshTokenHash)
	userId, err := s.repo.GetUserIdByRefreshTokenHash(ctx, refreshTokenHash)
	if err != nil {
		fmt.Printf("%d", 1)
		return nil, err
	}
	token, newRefreshToken := issueTokens(*userId)
	hashedRefreshToken := hashToken(newRefreshToken)
	if err != nil {
		fmt.Printf("%d", 2)
		return nil, err
	}
	err = s.repo.StoreRefreshTokenHash(ctx, *userId, hashedRefreshToken)
	if err != nil {
		fmt.Printf("%d", 3)
		return nil, err
	}
	return &domain.AuthResponse{
		Success:      true,
		Token:        &token,
		RefreshToken: &newRefreshToken,
	}, nil
}

func hashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func issueTokens(userId uint64) (string, string) {
	signedJwt, err := createJwtToken(userId)
	fmt.Println("Signed JWT:", signedJwt)
	if err != nil {
		fmt.Print("%v", err)
		return "", ""
	}
	refreshToken, err := generateRefreshToken(32)
	if err != nil {
		fmt.Print("%v", err)
		return "", ""
	}
	return signedJwt, refreshToken
}

func createJwtToken(userId uint64) (string, error) {
	cfg := config.Get()
	obfuscatedUserId := hide.Default.Uint64Obfuscate(userId)
	jwt := jwt.NewWithClaims(
		jwt.SigningMethodHS512,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprintf("%d", obfuscatedUserId),
		},
	)
	signedJwt, err := jwt.SignedString([]byte(cfg.Security.JWTSecret))
	if err != nil {
		return "", err
	}
	return signedJwt, nil
}

func generateRefreshToken(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	hasher := sha256.New()
	hasher.Write([]byte(token))
	hashBytes := hasher.Sum(nil)
	return base64.URLEncoding.EncodeToString(hashBytes)
}
