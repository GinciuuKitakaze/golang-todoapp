package core_jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
)

type TokenManager interface {
	GenerateToken(userID int) (string, error)
	ParseToken(token string) (int, error)
}

type JWTManager struct {
	config Config
}

func NewJWTManager(
	config Config,
) *JWTManager {
	return &JWTManager{
		config: config,
	}
}

// Генерация токена
func (t *JWTManager) GenerateToken(userID int) (string, error) {
	// Создаем claims (полезную нагрузку)
	claims := jwt.MapClaims{
		"userID": userID,
		"exp":    time.Now().Add(t.config.Ttl).Unix(),
	}
	// Создаем токен с указанным алгоритмом и claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен секретным ключом
	tokenString, err := token.SignedString([]byte(t.config.SecretKey))
	return tokenString, err
}

// Проверка и парсинг токена
func (t *JWTManager) ParseToken(tokenString string) (int, error) {
	// 1. Парсим токен с проверкой подписи
	token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверяем, что алгоритм подписи — HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}

		return []byte(t.config.SecretKey), nil
	})
	// 2. Если ошибка — возвращаем 0 и ошибку
	if err != nil {
		return 0, err
	}
	// 3. Извлекаем claims и достаём UserId
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("token claims are not of type *tokenClaims")
	}

	userIDFloat, ok := claims["userID"].(float64)
	if !ok {
		return 0, errors.New("userID not found or invalid type")
	}
	return int(userIDFloat), nil
}
