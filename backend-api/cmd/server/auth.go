package main

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func jwtSecret() []byte { return []byte(os.Getenv("JWT_SECRET")) }

func generateAccessToken(userID uuid.UUID, userName string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID.String(),
		"user_name": userName,
		"exp":       time.Now().Add(15 * time.Minute).Unix(),
		"iat":       time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtSecret())
}

func handleAuthRegister(c echo.Context) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}
	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "email, password and name are required"})
	}
	if len(req.Password) < 8 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "password must be at least 8 characters"})
	}
	cost, _ := strconv.Atoi(os.Getenv("BCRYPT_COST"))
	if cost < 12 {
		cost = 12
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), cost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
	}
	userID := uuid.New()
	_, err = dbPool.Exec(c.Request().Context(),
		"INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, $3, $4)",
		userID, strings.ToLower(req.Email), string(hash), req.Name)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return c.JSON(http.StatusConflict, map[string]string{"error": "email already registered"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"id": userID, "email": req.Email, "name": req.Name})
}

func handleAuthLogin(c echo.Context) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}
	var (
		id   uuid.UUID
		hash string
		name string
	)
	err := dbPool.QueryRow(c.Request().Context(),
		"SELECT id, password_hash, name FROM users WHERE email = $1",
		strings.ToLower(req.Email)).Scan(&id, &hash, &name)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
	}
	access, err := generateAccessToken(id, name)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
	}
	refresh := uuid.New().String()
	_, err = dbPool.Exec(c.Request().Context(),
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)",
		id, refresh, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create session"})
	}
	c.SetCookie(&http.Cookie{
		Name:     "iondomo_refresh",
		Value:    refresh,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int((7 * 24 * time.Hour).Seconds()),
	})
	return c.JSON(http.StatusOK, map[string]interface{}{
		"access_token": access,
		"user":         map[string]interface{}{"id": id, "name": name, "email": strings.ToLower(req.Email)},
	})
}

func handleAuthRefresh(c echo.Context) error {
	cookie, err := c.Cookie("iondomo_refresh")
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing refresh cookie"})
	}
	var (
		userID    uuid.UUID
		expiresAt time.Time
	)
	err = dbPool.QueryRow(c.Request().Context(),
		"SELECT user_id, expires_at FROM refresh_tokens WHERE token = $1",
		cookie.Value).Scan(&userID, &expiresAt)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid session"})
	}
	if time.Now().After(expiresAt) {
		dbPool.Exec(c.Request().Context(), "DELETE FROM refresh_tokens WHERE token = $1", cookie.Value)
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session expired"})
	}
	var name string
	if err := dbPool.QueryRow(c.Request().Context(), "SELECT name FROM users WHERE id = $1", userID).Scan(&name); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid session"})
	}
	access, err := generateAccessToken(userID, name)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
	}
	return c.JSON(http.StatusOK, map[string]string{"access_token": access})
}

func handleAuthPairDevice(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	var req struct {
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
	}
	if err := c.Bind(&req); err != nil || req.DeviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "device_id is required"})
	}
	token := uuid.New().String()
	id := uuid.New()
	_, err := dbPool.Exec(c.Request().Context(),
		"INSERT INTO devices (id, device_id, user_id, device_name, device_model, auth_token) VALUES ($1, $2, $3, $4, $5, $6)",
		id, req.DeviceID, userID, req.DeviceName, req.DeviceModel, token)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return c.JSON(http.StatusConflict, map[string]string{"error": "device already paired"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to pair device"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"device_pk": id, "auth_token": token})
}
