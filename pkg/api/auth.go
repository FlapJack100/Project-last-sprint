package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	PasswordHash string `json:"pwd"`
	jwt.RegisteredClaims
}

func getPasswordHash(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func generateToken(password string) (string, error) {
	passwordHash := getPasswordHash(password)
	claims := Claims{
		PasswordHash: passwordHash,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret := os.Getenv("TODO_PASSWORD")
	if secret == "" {
		secret = "default-secret-key"
	}
	return token.SignedString([]byte(secret))
}

func validateToken(tokenString string) bool {
	secret := os.Getenv("TODO_PASSWORD")
	if secret == "" {
		return false
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return false
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		currentHash := getPasswordHash(secret)
		return claims.PasswordHash == currentHash
	}

	return false
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		writeJSON(w, http.StatusOK, map[string]string{"token": ""})
		return
	}

	var reqData map[string]string
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	providedPassword, ok := reqData["password"]
	if !ok || providedPassword != password {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный пароль"})
		return
	}

	token, err := generateToken(password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			next(w, r)
			return
		}

		var jwtToken string
		cookie, err := r.Cookie("token")
		if err == nil {
			jwtToken = cookie.Value
		}

		if !validateToken(jwtToken) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Authentification required"})
			return
		}

		next(w, r)
	})
}
