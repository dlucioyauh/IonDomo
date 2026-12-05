package main

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func handleCreateRule(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	var req struct {
		DeviceID            string `json:"device_id"`
		AppName             string `json:"app_name"`
		IsBlocked           bool   `json:"is_blocked"`
		DailyLimitSeconds   int    `json:"daily_limit_seconds"`
		RequiresBibleUnlock bool   `json:"requires_bible_unlock"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}

	ruleID := uuid.New()
	_, err := dbPool.Exec(c.Request().Context(),
		`INSERT INTO parental_controls (id, user_id, device_id, app_name, is_blocked, daily_limit_seconds, requires_bible_unlock)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		ruleID, userID, req.DeviceID, req.AppName, req.IsBlocked, req.DailyLimitSeconds, req.RequiresBibleUnlock)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create rule"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"id": ruleID, "app_name": req.AppName})
}

func handleUpdateRule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	var req struct {
		IsBlocked           bool `json:"is_blocked"`
		DailyLimitSeconds   int  `json:"daily_limit_seconds"`
		RequiresBibleUnlock bool `json:"requires_bible_unlock"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}

	_, err = dbPool.Exec(c.Request().Context(),
		`UPDATE parental_controls SET is_blocked=$2, daily_limit_seconds=$3, requires_bible_unlock=$4 WHERE id=$1`,
		id, req.IsBlocked, req.DailyLimitSeconds, req.RequiresBibleUnlock)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update rule"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

func handleDeleteRule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	_, err = dbPool.Exec(c.Request().Context(), "DELETE FROM parental_controls WHERE id=$1", id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete rule"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}

func handleGetDeviceRules(c echo.Context) error {
	deviceID := c.Get("device_id").(string)
	rows, err := dbPool.Query(c.Request().Context(),
		`SELECT app_name, is_blocked, daily_limit_seconds, requires_bible_unlock
		 FROM parental_controls WHERE device_id = $1`, deviceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch rules"})
	}
	defer rows.Close()

	var rules []map[string]interface{}
	for rows.Next() {
		var appName string
		var blocked, bible bool
		var limit int
		if err := rows.Scan(&appName, &blocked, &limit, &bible); err != nil {
			continue
		}
		rules = append(rules, map[string]interface{}{
			"app_name":              appName,
			"is_blocked":            blocked,
			"daily_limit_seconds":   limit,
			"requires_bible_unlock": bible,
		})
	}
	blocked := []string{}
	for _, r := range rules {
		if b, ok := r["is_blocked"].(bool); ok && b {
			blocked = append(blocked, r["app_name"].(string))
		}
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"rules": rules, "blocked_apps": blocked})
}

func handleGetAppCatalog(c echo.Context) error {
	rows, err := dbPool.Query(c.Request().Context(),
		`SELECT app_name, label, is_system, risk_level FROM app_catalog LIMIT 500`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch catalog"})
	}
	defer rows.Close()

	var catalog []map[string]interface{}
	for rows.Next() {
		var appName, label, risk string
		var isSystem bool
		if err := rows.Scan(&appName, &label, &isSystem, &risk); err != nil {
			continue
		}
		catalog = append(catalog, map[string]interface{}{
			"app_name":   appName,
			"label":      label,
			"is_system":  isSystem,
			"risk_level": risk,
		})
	}
	// strconv é importado para uso futuro se precisarmos parsear query params
	_ = strconv.Itoa(0)
	return c.JSON(http.StatusOK, map[string]interface{}{"catalog": catalog})
}
