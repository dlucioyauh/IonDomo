package main

import (
	"context"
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

func generatePairingCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, 6)
	for i := range buf {
		u := uuid.New()
		buf[i] = alphabet[int(u[0])%len(alphabet)]
	}
	return string(buf)
}

func upsertPairedDevice(ctx context.Context, userID uuid.UUID, deviceID, deviceName, deviceModel string) (string, error) {
	token := uuid.New().String() + "-" + uuid.New().String()
	_, err := dbPool.Exec(ctx,
		`INSERT INTO devices (device_id, user_id, device_name, device_model, auth_token, paired_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (device_id) DO UPDATE SET
		   user_id = EXCLUDED.user_id,
		   device_name = CASE WHEN EXCLUDED.device_name <> '' THEN EXCLUDED.device_name ELSE devices.device_name END,
		   device_model = CASE WHEN EXCLUDED.device_model <> '' THEN EXCLUDED.device_model ELSE devices.device_model END,
		   auth_token = EXCLUDED.auth_token,
		   paired_at = NOW()`,
		deviceID, userID, deviceName, deviceModel, token)
	if err != nil {
		return "", err
	}
	return token, nil
}

func handleAuthCreatePairingCode(c echo.Context) error {
	rawUserID := c.Get("user_id")
	userID, ok := rawUserID.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
	}
	_ = c.Bind(&req)

	code := generatePairingCode()
	expiresAt := time.Now().UTC().Add(15 * time.Minute)
	_, err := dbPool.Exec(c.Request().Context(),
		`INSERT INTO device_pairing_codes (code, user_id, device_name, device_model, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		code, userID, strings.TrimSpace(req.DeviceName), strings.TrimSpace(req.DeviceModel), expiresAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create pairing code"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"code":       code,
		"expires_at": expiresAt,
	})
}

func handleAuthClaimPairingCode(c echo.Context) error {
	var req struct {
		Code        string `json:"code"`
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	deviceID := strings.TrimSpace(req.DeviceID)
	if code == "" || deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "code and device_id are required"})
	}

	ctx := c.Request().Context()
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to start transaction"})
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID
	var codeDeviceName, codeDeviceModel string
	var expiresAt time.Time
	var usedAt *time.Time
	err = tx.QueryRow(ctx,
		`SELECT user_id, device_name, device_model, expires_at, used_at
		 FROM device_pairing_codes
		 WHERE code = $1
		 FOR UPDATE`,
		code).Scan(&userID, &codeDeviceName, &codeDeviceModel, &expiresAt, &usedAt)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "invalid pairing code"})
	}
	if usedAt != nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": "pairing code already used"})
	}
	if time.Now().UTC().After(expiresAt) {
		return c.JSON(http.StatusGone, map[string]string{"error": "pairing code expired"})
	}

	finalName := strings.TrimSpace(req.DeviceName)
	if finalName == "" {
		finalName = codeDeviceName
	}
	finalModel := strings.TrimSpace(req.DeviceModel)
	if finalModel == "" {
		finalModel = codeDeviceModel
	}

	token := uuid.New().String() + "-" + uuid.New().String()
	_, err = tx.Exec(ctx,
		`INSERT INTO devices (device_id, user_id, device_name, device_model, auth_token, paired_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (device_id) DO UPDATE SET
		   user_id = EXCLUDED.user_id,
		   device_name = CASE WHEN EXCLUDED.device_name <> '' THEN EXCLUDED.device_name ELSE devices.device_name END,
		   device_model = CASE WHEN EXCLUDED.device_model <> '' THEN EXCLUDED.device_model ELSE devices.device_model END,
		   auth_token = EXCLUDED.auth_token,
		   paired_at = NOW()`,
		deviceID, userID, finalName, finalModel, token)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to pair device"})
	}

	_, err = tx.Exec(ctx,
		`UPDATE device_pairing_codes SET used_at = NOW() WHERE code = $1`,
		code)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to consume pairing code"})
	}

	if err := tx.Commit(ctx); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to commit pairing"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"device_id":  deviceID,
		"auth_token": token,
	})
}

func handleAuthPairDevice(c echo.Context) error {
	rawUserID := c.Get("user_id")
	userID, ok := rawUserID.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
	}
	if err := c.Bind(&req); err != nil || strings.TrimSpace(req.DeviceID) == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "device_id is required"})
	}
	token, err := upsertPairedDevice(c.Request().Context(), userID, strings.TrimSpace(req.DeviceID), strings.TrimSpace(req.DeviceName), strings.TrimSpace(req.DeviceModel))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to pair device"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"device_id":  strings.TrimSpace(req.DeviceID),
		"auth_token": token,
	})
}
