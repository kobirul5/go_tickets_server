package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"time"
)

const (
	jwtSecretKey = "your-secret-key" // Replace
	defaultTokenExpiry = time.Hour * 24 // 1 day
)

type JWTClaims struct {
	UserId uint `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type JWTService struct {
	GenerateToken (userId uint, name string, email string) (string, error)
	ValidateToken (tokenString string) (*JWTClaims, error)
}

type jwtService struct{
	secretKey string
	tokenExpiry time.Duration
}

func NewJWTService(secretKey string, tokenExpiry time.Duration) JWTService {
	
return &jwtService{
		secretKey: secretKey,
		tokenExpiry: tokenExpiry,
	}
}

func (s *jwtService) GenerateToken(userId uint, name string, email string) (string, error) {

	// create claims
	claims := &JWTClaims{
		UserId: userId,
		Name:   name,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

