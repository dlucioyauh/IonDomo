package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	ionmw "github.com/dlucioyauh/IonDomo/backend-api/internal/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/time/rate"
)

var dbPool *pgxpool.Pool

// ===== TELEMETRIA (batch de todos os apps) =====
type AppUsage struct {
	AppName         string `json:"app_name"`
	DurationSeconds int    `json:"duration_seconds"`
}

type TelemetryPayload struct {
	DeviceID string     `json:"device_id"`
	Date     string     `json:"date"`
	Apps     []AppUsage `json:"apps"`
}

func handleTelemetry(c echo.Context) error {
	reqID := c.Response().Header().Get(echo.HeaderXRequestID)
	var payload TelemetryPayload
	if err := c.Bind(&payload); err != nil {
		log.Warn().Err(err).Str("request_id", reqID).Msg("Invalid telemetry payload")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid payload"})
	}
	// SEGURANCA: device_id vem do token (middleware), NAO do body
	deviceID, _ := c.Get("device_id").(string)
	if deviceID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "device nao autenticado"})
	}
	if len(payload.Apps) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Missing apps"})
	}
	now := time.Now()
	for _, app := range payload.Apps {
		_, err := dbPool.Exec(context.Background(),
			`INSERT INTO app_usage (time, device_id, app_name, duration_seconds, date)
			 VALUES ($1, $2, $3, $4, $5)`,
			now, deviceID, app.AppName, app.DurationSeconds, payload.Date)
		if err != nil {
			log.Error().Err(err).Str("app", app.AppName).Msg("Failed to insert app usage")
		}
	}
	log.Info().Str("request_id", reqID).Str("device", deviceID).
		Int("apps_count", len(payload.Apps)).Msg("Telemetry batch saved")
	return c.JSON(http.StatusAccepted, map[string]interface{}{
		"status": "accepted", "apps_saved": len(payload.Apps),
	})
}

// ===== CATÁLOGO DE APPS (label + ícone + risco por FATOS) =====
type CatalogApp struct {
	AppName          string `json:"app_name"`
	Label            string `json:"label"`
	IsSystem         bool   `json:"is_system"`
	IconBase64       string `json:"icon_base64"`
	HasOverlay       bool   `json:"has_overlay"`
	HasAccessibility bool   `json:"has_accessibility"`
	InstallingPkg    string `json:"installing_package"`
	IsSideload       bool   `json:"is_sideload"`
}

// Lista negra CURADA de mods REAIS (nunca heurística por nome)
var modBlacklist = map[string]bool{
	"com.gbwhatsapp": true, "com.yowhatsapp": true, "com.whatsappplus": true,
	"com.fmwhatsapp": true, "com.gowhatsapp": true, "com.whatsapp.a1": true,
	"com.wa.mod": true, "com.gbinstafeed": true,
}

func computeRisk(a CatalogApp) (string, string) {
	var reasons []string
	level := "safe"
	if modBlacklist[a.AppName] {
		reasons = append(reasons, "App modificado (não oficial)")
		level = "high"
	}
	if a.HasAccessibility {
		reasons = append(reasons, "Acesso via Acessibilidade (pode burlar bloqueio)")
		level = "high"
	}
	if a.HasOverlay {
		reasons = append(reasons, "Desenha sobre outros apps")
		if level == "safe" {
			level = "caution"
		}
	}
	if a.IsSideload {
		reasons = append(reasons, "Instalado fora da Play Store")
		if level == "safe" {
			level = "caution"
		}
	}
	if len(reasons) == 0 {
		return "safe", ""
	}
	out := ""
	for i, r := range reasons {
		if i > 0 {
			out += "; "
		}
		out += r
	}
	return level, out
}

func handleAppCatalog(c echo.Context) error {
	reqID := c.Response().Header().Get(echo.HeaderXRequestID)
	var payload struct {
		DeviceID string       `json:"device_id"`
		Apps     []CatalogApp `json:"apps"`
	}
	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid payload"})
	}
	saved := 0
	for _, a := range payload.Apps {
		level, reasons := computeRisk(a)
		_, err := dbPool.Exec(context.Background(),
			`INSERT INTO app_catalog (app_name, label, is_system, icon_base64, risk_level, risk_reasons, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, NOW())
			 ON CONFLICT (app_name) DO UPDATE SET
				label = EXCLUDED.label, is_system = EXCLUDED.is_system,
				icon_base64 = EXCLUDED.icon_base64, risk_level = EXCLUDED.risk_level,
				risk_reasons = EXCLUDED.risk_reasons, updated_at = NOW()`,
			a.AppName, a.Label, a.IsSystem, a.IconBase64, level, reasons)
		if err == nil {
			saved++
		}
	}
	log.Info().Str("request_id", reqID).Int("apps", saved).Msg("App catalog synced")
	return c.JSON(http.StatusAccepted, map[string]int{"saved": saved})
}

// ===== DASHBOARD (label real + risco) =====
type DashboardApp struct {
	AppName         string `json:"app_name"`
	DurationSeconds int    `json:"duration_seconds"`
	IsBlocked       bool   `json:"is_blocked"`
	DailyLimit      int    `json:"daily_limit_seconds"`
	RequiresBible   bool   `json:"requires_bible_unlock"`
	IsSystem        bool   `json:"is_system"`
	Icon            string `json:"icon"`
	Label           string `json:"label"`
	RiskLevel       string `json:"risk_level"`
	RiskReasons     string `json:"risk_reasons"`
}

func handleGetDashboard(c echo.Context) error {
	reqID := c.Response().Header().Get(echo.HeaderXRequestID)
	deviceID := c.QueryParam("device_id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "device_id obrigatorio"})
	}
	userID := ionmw.GetUserIDFromJWT(c)
	query := `
		SELECT
			a.app_name,
			MAX(a.duration_seconds) as total_duration,
			COALESCE(p.is_blocked, FALSE) as is_blocked,
			COALESCE(p.daily_limit_seconds, 0) as daily_limit,
			COALESCE(p.requires_bible_unlock, FALSE) as requires_bible,
			COALESCE(ac.is_system, FALSE) as is_system,
			COALESCE(ac.icon_base64, '') as icon,
			COALESCE(ac.label, '') as label,
			COALESCE(ac.risk_level, 'safe') as risk_level,
			COALESCE(ac.risk_reasons, '') as risk_reasons
		FROM app_usage a
		LEFT JOIN parental_controls p ON a.device_id = p.device_id AND a.app_name = p.app_name
		LEFT JOIN app_catalog ac ON a.app_name = ac.app_name
		WHERE a.device_id = $1 AND a.time >= NOW() - INTERVAL '24 hours'
			AND a.app_name != 'com.ionkod.iondomo'
			AND COALESCE(ac.is_system, FALSE) = FALSE
		GROUP BY a.app_name, p.is_blocked, p.daily_limit_seconds, p.requires_bible_unlock,
				 ac.is_system, ac.icon_base64, ac.label, ac.risk_level, ac.risk_reasons
		ORDER BY total_duration DESC
		LIMIT 50
	`
	var apps []DashboardApp
	totalTime := 0
	ctx := c.Request().Context()
	err := ionmw.WithRLS(ctx, dbPool, userID, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, deviceID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var app DashboardApp
			if err := rows.Scan(&app.AppName, &app.DurationSeconds, &app.IsBlocked, &app.DailyLimit,
				&app.RequiresBible, &app.IsSystem, &app.Icon, &app.Label, &app.RiskLevel, &app.RiskReasons); err != nil {
				continue
			}
			totalTime += app.DurationSeconds
			apps = append(apps, app)
		}
		return rows.Err()
	})
	if err != nil {
		log.Error().Err(err).Str("request_id", reqID).Msg("Dashboard query failed")
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status": "success", "data": apps, "total_time": totalTime,
		"date": time.Now().Format("2006-01-02"),
	})
}

// ===== CONTROLES PARENTAIS =====
func handleToggleBlock(c echo.Context) error {
	var req struct {
		DeviceID string `json:"device_id"`
		AppName  string `json:"app_name"`
		Blocked  bool   `json:"is_blocked"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}
	_, err := dbPool.Exec(context.Background(),
		`INSERT INTO parental_controls (device_id, app_name, is_blocked, updated_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (device_id, app_name) DO UPDATE SET
			is_blocked = EXCLUDED.is_blocked, updated_at = NOW()`,
		req.DeviceID, req.AppName, req.Blocked)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}
	log.Info().Str("device", req.DeviceID).Str("app", req.AppName).Bool("blocked", req.Blocked).Msg("Parental control updated")
	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

func handleSetLimit(c echo.Context) error {
	var req struct {
		DeviceID string `json:"device_id"`
		AppName  string `json:"app_name"`
		LimitSec int    `json:"daily_limit_seconds"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}
	_, err := dbPool.Exec(context.Background(),
		`INSERT INTO parental_controls (device_id, app_name, daily_limit_seconds, updated_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (device_id, app_name) DO UPDATE SET
			daily_limit_seconds = EXCLUDED.daily_limit_seconds, updated_at = NOW()`,
		req.DeviceID, req.AppName, req.LimitSec)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

type DeviceRules struct {
	BlockedApps []string       `json:"blocked_apps"`
	Limits      map[string]int `json:"limits"` // app_name -> seconds
}

func handleGetRules(c echo.Context) error {
	deviceID := c.QueryParam("device_id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "device_id required"})
	}

	query := `
		SELECT app_name, is_blocked, daily_limit_seconds 
		FROM parental_controls 
		WHERE device_id = $1 AND (is_blocked = TRUE OR daily_limit_seconds > 0)
	`
	rows, err := dbPool.Query(context.Background(), query, deviceID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch rules")
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}
	defer rows.Close()

	rules := DeviceRules{
		BlockedApps: []string{},
		Limits:      make(map[string]int),
	}

	for rows.Next() {
		var appName string
		var isBlocked bool
		var limit int
		if err := rows.Scan(&appName, &isBlocked, &limit); err != nil {
			continue
		}
		if isBlocked {
			rules.BlockedApps = append(rules.BlockedApps, appName)
		}
		if limit > 0 {
			rules.Limits[appName] = limit
		}
	}

	log.Info().Str("device", deviceID).Int("blocked", len(rules.BlockedApps)).Msg("Rules fetched")
	return c.JSON(http.StatusOK, rules)
}

// ================= BIBLE UNLOCK (Issue #11 - Parte A) =================

type BibleAPIResponse struct {
	Reference string `json:"reference"`
	Content   string `json:"content"`
}

func handleGetBibleChapter(c echo.Context) error {
	book := c.Param("book")
	var chapter int
	if _, err := fmt.Sscanf(c.Param("chapter"), "%d", &chapter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid chapter"})
	}

	var content string
	err := dbPool.QueryRow(context.Background(),
		`SELECT content FROM bible_chapters_cache WHERE LOWER(book)=LOWER($1) AND chapter=$2`,
		book, chapter).Scan(&content)

	if err != nil {
		// Fonte offline-first: bible_chapters.verses (dados locais curados)
		var versesJSON []byte
		if vErr := dbPool.QueryRow(context.Background(),
			`SELECT verses FROM bible_chapters WHERE LOWER(book)=LOWER($1) AND chapter=$2`,
			book, chapter).Scan(&versesJSON); vErr == nil && len(versesJSON) > 0 {
			var verses []struct {
				N int    `json:"n"`
				T string `json:"t"`
			}
			if json.Unmarshal(versesJSON, &verses) == nil && len(verses) > 0 {
				for _, v := range verses {
					content += fmt.Sprintf("%d %s\n", v.N, v.T)
				}
				_, _ = dbPool.Exec(context.Background(),
					`INSERT INTO bible_chapters_cache (book, chapter, content) VALUES (LOWER($1),$2,$3)
					 ON CONFLICT (book, chapter) DO UPDATE SET content=EXCLUDED.content, fetched_at=NOW()`,
					book, chapter, content)
			}
		}
	}

	if content == "" {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "capitulo nao disponivel"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"book": book, "chapter": chapter,
		"content":               content,
		"substitutions_applied": false,
		"translation":           "Bíblia Livre (BLIVRE, 2018)",
		"license":               "CC BY 3.0 BR",
		"license_url":           "https://creativecommons.org/licenses/by/3.0/br/",
		"attribution":           "Bíblia Livre (BLIVRE, 2018) © Diego Santos, Mario Sérgio e Marco Teles — Projeto Bíblia Livre / ebible.org. Licença CC BY 3.0 BR. Texto sem notas de rodapé e títulos de seção.",
	})
}

func handleGetBibleQuiz(c echo.Context) error {
	book := c.Param("book")
	var chapter int
	if _, err := fmt.Sscanf(c.Param("chapter"), "%d", &chapter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid chapter"})
	}

	rows, err := dbPool.Query(context.Background(),
		`SELECT id, question, options, correct_index FROM bible_quizzes
		 WHERE book=$1 AND chapter=$2 AND status='approved' ORDER BY id LIMIT 3`, book, chapter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	defer rows.Close()

	type QuizQuestion struct {
		ID       int      `json:"id"`
		Question string   `json:"question"`
		Options  []string `json:"options"`
	}
	var questions []QuizQuestion
	for rows.Next() {
		var q QuizQuestion
		var optsJSON []byte
		var correctIdx int
		if err := rows.Scan(&q.ID, &q.Question, &optsJSON, &correctIdx); err != nil {
			continue
		}
		var opts []string
		_ = json.Unmarshal(optsJSON, &opts)
		q.Options = opts
		questions = append(questions, q)
	}
	if len(questions) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "quiz not available"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"book": book, "chapter": chapter, "questions": questions,
	})
}

func handleSubmitBibleQuiz(c echo.Context) error {
	var req struct {
		DeviceID string `json:"device_id"`
		AppName  string `json:"app_name"`
		Book     string `json:"book"`
		Chapter  int    `json:"chapter"`
		Answers  []struct {
			ID          int `json:"id"`
			AnswerIndex int `json:"answer_index"`
		} `json:"answers"`
		Summary string `json:"summary"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	}

	if tok := c.Request().Header.Get("X-Device-Token"); tok != "" {
		var dev string
		if err := dbPool.QueryRow(context.Background(),
			`SELECT device_id FROM devices WHERE auth_token=$1`, tok).Scan(&dev); err == nil && dev != "" {
			req.DeviceID = dev
		}
	}

	if req.DeviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "device_id obrigatorio"})
	}
	if req.Book == "" || req.Chapter == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "book e chapter obrigatorios"})
	}
	if len(req.Answers) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "nenhuma resposta enviada"})
	}

	score := 0
	var details []map[string]interface{}
	for _, ans := range req.Answers {
		var correctIdx int
		err := dbPool.QueryRow(context.Background(),
			`SELECT correct_index FROM bible_quizzes WHERE id=$1 AND status='approved'`, ans.ID).Scan(&correctIdx)
		if err != nil {
			continue
		}
		correct := ans.AnswerIndex == correctIdx
		if correct {
			score++
		}
		details = append(details, map[string]interface{}{
			"question_id": ans.ID, "answer": ans.AnswerIndex,
			"correct": correctIdx, "is_right": correct,
		})
	}

	total := len(req.Answers)
	if total == 0 {
		total = 1
	}
	unlocked := score >= 2

	questionsJSON, _ := json.Marshal(details)
	_, err := dbPool.Exec(context.Background(),
		`INSERT INTO bible_unlocks (device_id, app_name, bible_book, bible_chapter, questions, answers, summary, score, unlocked, completed_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7, $8, $9, NOW())`,
		req.DeviceID, req.AppName, req.Book, req.Chapter,
		questionsJSON, questionsJSON, req.Summary, score, unlocked)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "save failed"})
	}

	if unlocked {
		_, _ = dbPool.Exec(context.Background(),
			`INSERT INTO parental_controls (device_id, app_name, is_blocked, updated_at)
			 VALUES ($1, $2, FALSE, NOW())
			 ON CONFLICT (device_id, app_name) DO UPDATE SET is_blocked=FALSE, requires_bible_unlock=FALSE, updated_at=NOW()`,
			req.DeviceID, req.AppName)
	}

	xpAwarded := 0
	if unlocked {
		if n, err := awardForgeXP(req.DeviceID, req.Book, req.Chapter, score); err == nil {
			xpAwarded = n
		}
	}

	auditLog(req.DeviceID, "device", "bible_submit", req.AppName, questionsJSON)
	if unlocked {
		auditLog(req.DeviceID, "device", "bible_unlock", req.AppName, questionsJSON)
	}

	msg := "Desbloqueado por 2 horas!"
	if !unlocked {
		msg = "Score insuficiente. Tente ler novamente."
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"score": score, "total": len(req.Answers),
		"unlocked": unlocked, "time_granted_sec": 7200, "message": msg,
		"xp_awarded": xpAwarded,
	})
}

func handleGetParentReports(c echo.Context) error {
	if err := requireParent(c); err != nil {
		return err
	}
	deviceID := c.QueryParam("device_id")
	query := `SELECT id, bible_book, bible_chapter, app_name, score, unlocked, summary, completed_at
	          FROM bible_unlocks`
	var args []interface{}
	if deviceID != "" {
		query += " WHERE device_id = $1"
		args = append(args, deviceID)
	}
	query += " ORDER BY completed_at DESC LIMIT 50"

	rows, err := dbPool.Query(context.Background(), query, args...)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	defer rows.Close()

	type Report struct {
		ID        int       `json:"id"`
		Book      string    `json:"book"`
		Chapter   int       `json:"chapter"`
		AppName   string    `json:"app_name"`
		Score     int       `json:"score"`
		Unlocked  bool      `json:"unlocked"`
		Summary   *string   `json:"summary"`
		Completed time.Time `json:"completed_at"`
	}
	var reports []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.ID, &r.Book, &r.Chapter, &r.AppName, &r.Score, &r.Unlocked, &r.Summary, &r.Completed); err != nil {
			continue
		}
		reports = append(reports, r)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"reports": reports, "count": len(reports)})
}

func handleGetBibleNext(c echo.Context) error {
	var book string
	var chapter int
	err := dbPool.QueryRow(context.Background(),
		`SELECT q.book, q.chapter FROM bible_quizzes q JOIN bible_chapters c ON LOWER(c.book)=LOWER(q.book) AND c.chapter=q.chapter WHERE q.status='approved' GROUP BY q.book, q.chapter ORDER BY random() LIMIT 1`).Scan(&book, &chapter)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "quiz not available"})
	}
	c.SetParamNames("book", "chapter")
	c.SetParamValues(book, fmt.Sprintf("%d", chapter))
	return handleGetBibleQuiz(c)
}

func handleGetBibleRequired(c echo.Context) error {
	deviceID, _ := c.Get("device_id").(string)
	if deviceID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "device nao autenticado"})
	}
	ctx := context.Background()
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "tx error"})
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.device_id', $1, true)`, deviceID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "rls ctx error"})
	}
	rows, err := tx.Query(ctx,
		`SELECT app_name FROM parental_controls WHERE device_id=$1 AND requires_bible_unlock=TRUE`, deviceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	apps := []string{}
	for rows.Next() {
		var a string
		if rows.Scan(&a) == nil {
			apps = append(apps, a)
		}
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "commit error"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"bible_apps": apps})
}

func handleForgeLeaderboard(c echo.Context) error {
	rows, err := dbPool.Query(context.Background(), `
		SELECT user_id, score, title
		FROM forge_public_rank
		ORDER BY score DESC LIMIT 50`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	defer rows.Close()
	type entry struct {
		UserID string `json:"user_id"`
		Score  int64  `json:"score"`
		Title  string `json:"title"`
	}
	out := []entry{}
	for rows.Next() {
		var e entry
		var title *string
		if rows.Scan(&e.UserID, &e.Score, &title) == nil {
			if title != nil {
				e.Title = *title
			}
			out = append(out, e)
		}
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"leaderboard": out})
}

func handleForgeMe(c echo.Context) error {
	userID := ionmw.GetUserIDFromJWT(c)
	ctx := context.Background()
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "tx error"})
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, userID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "rls ctx error"})
	}
	var guc string
	_ = tx.QueryRow(ctx, `SELECT current_setting('app.user_id', true)`).Scan(&guc)
	c.Logger().Info("rls readback guc=" + guc + " userID=" + userID)
	attrs, err := tx.Query(ctx, `
		SELECT a.key, a.label, ua.xp, ua.level
		FROM forge_user_attributes ua JOIN forge_attributes a ON a.id = ua.attribute_id
		WHERE ua.user_id = $1`, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	list := []map[string]interface{}{}
	for attrs.Next() {
		var key, label string
		var xp, level int
		if attrs.Scan(&key, &label, &xp, &level) == nil {
			list = append(list, map[string]interface{}{"key": key, "label": label, "xp": xp, "level": level})
		}
	}
	if err := attrs.Err(); err != nil {
		c.Logger().Error(err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "rows error", "detail": err.Error()})
	}
	attrs.Close()
	if err := tx.Commit(ctx); err != nil {
		c.Logger().Error(err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "commit error", "detail": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"attributes": list})
}

func forgeLevelForXP(xp int) int {
	level := 1
	for xp >= level*100 {
		xp -= level * 100
		level++
	}
	return level
}

func handleReportError(c echo.Context) error {
	var req struct {
		Message string `json:"message"`
		Stack   string `json:"stack"`
		URL     string `json:"url"`
	}
	if err := c.Bind(&req); err != nil || req.Message == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "message obrigatorio"})
	}
	_, err := dbPool.Exec(context.Background(),
		`INSERT INTO error_reports(message, stack, url, user_agent) VALUES($1,$2,$3,$4)`,
		req.Message, req.Stack, req.URL, c.Request().UserAgent())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "db error"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "received"})
}

var ipLimiters = struct {
	sync.Mutex
	m map[string]*rate.Limiter
}{m: map[string]*rate.Limiter{}}

func rateLimitMW(r rate.Limit, burst int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()
			ipLimiters.Lock()
			lim, ok := ipLimiters.m[ip]
			if !ok {
				lim = rate.NewLimiter(r, burst)
				ipLimiters.m[ip] = lim
			}
			ipLimiters.Unlock()
			if !lim.Allow() {
				return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "rate limit excedido"})
			}
			return next(c)
		}
	}
}

func auditLog(actorID, actorRole, action, target string, payload []byte) {
	if dbPool == nil {
		return
	}
	_, _ = dbPool.Exec(context.Background(),
		`INSERT INTO audit_log(actor_id, actor_role, action, target, payload) VALUES($1,$2,$3,$4,$5::jsonb)`,
		actorID, actorRole, action, target, payload)
}

func requireParent(c echo.Context) error {
	userID := ionmw.GetUserIDFromJWT(c)
	if userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "nao autenticado"})
	}
	var role string
	if err := dbPool.QueryRow(context.Background(), `SELECT role FROM users WHERE id=$1`, userID).Scan(&role); err != nil || role != "parent" {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "apenas pais acessam relatorios"})
	}
	return nil
}

// awardForgeXP credita XP de Fe pela leitura biblica. Idempotente por device|livro|capitulo|dia.
// Corre em tx com app.user_id setado: o RLS das tabelas forge continua valendo.
func awardForgeXP(deviceID, book string, chapter, score int) (int, error) {
	ctx := context.Background()
	var uid string
	if err := dbPool.QueryRow(ctx, `SELECT COALESCE(user_id::text,'') FROM devices WHERE device_id=$1`, deviceID).Scan(&uid); err != nil || uid == "" {
		return 0, nil
	}
	var attrID int
	if err := dbPool.QueryRow(ctx, `SELECT id FROM forge_attributes WHERE key='fe'`).Scan(&attrID); err != nil {
		return 0, nil
	}
	delta := score * 10
	dedup := fmt.Sprintf("%s|%s|%d|%s", deviceID, book, chapter, time.Now().Format("2006-01-02"))
	ref, _ := json.Marshal(map[string]interface{}{
		"device_id": deviceID, "book": book, "chapter": chapter, "score": score, "dedup_key": dedup,
	})
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id',$1,true)`, uid); err != nil {
		return 0, err
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM forge_points_ledger WHERE ref->>'dedup_key'=$1`, dedup).Scan(&n); err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO forge_points_ledger (user_id, attribute_id, delta, reason, source, ref)
		 VALUES ($1::uuid,$2,$3,$4,'bible_unlock',$5::jsonb)`,
		uid, attrID, delta, "bible_unlock", ref); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO forge_user_attributes (user_id, attribute_id, xp, level, updated_at)
		 VALUES ($1::uuid,$2,$3,1+$3/100,NOW())
		 ON CONFLICT (user_id, attribute_id) DO UPDATE
		 SET xp = forge_user_attributes.xp + EXCLUDED.xp,
		     level = 1 + (forge_user_attributes.xp + EXCLUDED.xp)/100,
		     updated_at = NOW()`,
		uid, attrID, delta); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO forge_public_rank (user_id, score, title, updated_at)
		 SELECT $1::uuid,
		        COALESCE((SELECT sum(delta) FROM forge_points_ledger WHERE user_id=$1::uuid),0),
		        (SELECT title FROM forge_titles WHERE user_id=$1::uuid ORDER BY created_at DESC LIMIT 1),
		        NOW()
		 ON CONFLICT (user_id) DO UPDATE SET score=EXCLUDED.score, title=EXCLUDED.title, updated_at=NOW()`,
		uid); err != nil {
		return 0, err
	}
	return delta, tx.Commit(ctx)
}

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"})

	dbConfig, err := pgxpool.ParseConfig(func() string {
		if d := os.Getenv("DATABASE_URL"); d != "" {
			return d
		}
		return "postgres://iondomo:iondomo123@localhost:5432/iondomo_db"
	}())
	if err != nil {
		log.Fatal().Err(err).Msg("Unable to parse db config")
	}
	dbPool, err = pgxpool.NewWithConfig(context.Background(), dbConfig)
	if err != nil {
		log.Fatal().Err(err).Msg("Unable to create pool")
	}
	defer dbPool.Close()
	if err := dbPool.Ping(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("Unable to ping database")
	}
	log.Info().Msg("Database connection established")

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.Logger())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     corsOrigins(),
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, "X-Device-Token"},
		AllowCredentials: true,
		MaxAge:           86400,
	}))
	e.Use(middleware.BodyLimit("5M"))

	// ===== AUTH =====
	// ===== AUTH (público) =====
	e.POST("/api/v1/auth/register", handleAuthRegister, rateLimitMW(2, 5))
	e.POST("/api/v1/auth/login", handleAuthLogin, rateLimitMW(2, 5))
	e.POST("/api/v1/auth/refresh", handleAuthRefresh, rateLimitMW(2, 5))
	e.POST("/api/v1/auth/device-pair/claim", handleAuthClaimPairingCode, rateLimitMW(2, 5))

	// ===== ROTAS DE PAI (JWT) =====
	e.POST("/api/v1/report", handleReportError, rateLimitMW(2, 5))
	protected := e.Group("/api/v1", jwtAuthMiddleware())
	protected.POST("/auth/device-pair", handleAuthPairDevice)
	protected.POST("/auth/pairing-codes", handleAuthCreatePairingCode)
	protected.GET("/dashboard", handleGetDashboard)
	protected.GET("/forge/leaderboard", handleForgeLeaderboard, rateLimitMW(10, 20))
	protected.GET("/forge/me", handleForgeMe, rateLimitMW(10, 20))
	protected.POST("/rules", handleCreateRule)
	protected.GET("/rules", handleGetRules)
	protected.PUT("/rules/:id", handleUpdateRule)
	protected.DELETE("/rules/:id", handleDeleteRule)

	// ===== ROTAS DE DEVICE (token simples) =====
	device := e.Group("/api/v1", deviceAuthMiddleware())
	device.GET("/device/rules", handleGetDeviceRules)
	device.GET("/device/bible-required", handleGetBibleRequired)
	device.POST("/telemetry", handleTelemetry)
	device.GET("/app-catalog", handleGetAppCatalog)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})
	protected.GET("/dashboard", handleGetDashboard)
	e.POST("/api/v1/app-catalog", handleAppCatalog)
	protected.POST("/control/block", handleToggleBlock)
	protected.POST("/control/limit", handleSetLimit)
	protected.GET("/rules", handleGetRules)

	e.GET("/api/v1/bible/chapter/:book/:chapter", handleGetBibleChapter)
	e.GET("/api/v1/bible/quiz/:book/:chapter", handleGetBibleQuiz)
	e.GET("/api/v1/bible/next", handleGetBibleNext)
	e.POST("/api/v1/bible/submit", handleSubmitBibleQuiz)
	protected.GET("/parent/reports", handleGetParentReports)

	go func() {
		log.Info().Str("addr", "0.0.0.0:8080").Msg("IonDomo Backend started")
		if err := e.Start("0.0.0.0:8080"); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	e.Shutdown(ctx)
	log.Info().Msg("Server stopped gracefully")
}
