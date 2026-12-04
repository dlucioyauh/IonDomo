package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func corsOrigins() []string {
	return strings.Split(os.Getenv("CORS_ORIGINS"), ",")
}

// legacyDeviceAllowed libera endpoints de device sem token APENAS em dev/staging
// (DEVICE_LEGACY_AUTH=true). Em producao a flag fica off e tudo exige credencial.
// TODO: remover quando o pareamento X-Device-Token existir (issue de pairing).
func legacyDeviceAllowed(c echo.Context) bool {
	if os.Getenv("DEVICE_LEGACY_AUTH") != "true" {
		return false
	}
	switch c.Request().URL.Path {
	case "/api/v1/telemetry", "/api/v1/app-catalog", "/api/v1/device/rules":
		return true
	case "/api/v1/rules":
		return c.QueryParam("device_id") != ""
	}
	return false
}

func jwtAuthMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if legacyDeviceAllowed(c) {
				return next(c)
			}
			header := c.Request().Header.Get("Authorization")
			parts := strings.Split(header, " ")
			if header == "" || len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing or invalid authorization header"})
			}
			token, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, echo.ErrUnauthorized
				}
				return jwtSecret(), nil
			})
			if err != nil || !token.Valid {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claims"})
			}
			userIDStr, _ := claims["user_id"].(string)
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user_id"})
			}
			c.Set("user_id", userID)
			c.Set("user_name", claims["user_name"])
			return next(c)
		}
	}
}

func deviceAuthMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if legacyDeviceAllowed(c) {
				return next(c)
			}
			token := c.Request().Header.Get("X-Device-Token")
			if token == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing device token"})
			}
			var deviceID string
			err := dbPool.QueryRow(c.Request().Context(),
				"SELECT device_id FROM devices WHERE auth_token = $1", token).Scan(&deviceID)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid device token"})
			}
			c.Set("device_id", deviceID)
			return next(c)
		}
	}
}
