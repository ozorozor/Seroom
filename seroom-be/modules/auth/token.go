package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	auth_models "starter-service/modules/auth/models"
)

var (
	tokenKey []byte
	keyOnce  sync.Once
	keyErr   error
)

func signingKey() ([]byte, error) {
	keyOnce.Do(func() {
		if configured := os.Getenv("TOKEN_SECRET"); configured != "" {
			if len(configured) < 32 {
				keyErr = errors.New("TOKEN_SECRET must be at least 32 characters")
				return
			}
			tokenKey = []byte(configured)
			return
		}

		tokenKey = make([]byte, 32)
		if _, err := rand.Read(tokenKey); err != nil {
			keyErr = err
			return
		}
		log.Println("WARNING: TOKEN_SECRET is not configured; sessions will expire when the service restarts")
	})
	return tokenKey, keyErr
}

func CreateToken(user auth_models.User) (string, error) {
	key, err := signingKey()
	if err != nil {
		return "", err
	}

	claims := auth_models.Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		Expires:  time.Now().Add(12 * time.Hour).Unix(),
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + sign(encoded, key), nil
}

func ParseToken(token string) (auth_models.Claims, error) {
	var claims auth_models.Claims
	key, err := signingKey()
	if err != nil {
		return claims, err
	}

	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return claims, errors.New("invalid token")
	}
	expected := sign(parts[0], key)
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return claims, errors.New("invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims, errors.New("invalid token payload")
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return claims, errors.New("invalid token claims")
	}
	if claims.UserID == "" || claims.Expires <= time.Now().Unix() {
		return claims, errors.New("expired or invalid token")
	}
	return claims, nil
}

func sign(value string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
