package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fymd/personal-assistant/backend/internal/ai"
	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/auth/sms"
	"github.com/fymd/personal-assistant/backend/internal/config"
	"github.com/fymd/personal-assistant/backend/internal/db"
	"github.com/fymd/personal-assistant/backend/internal/httpx"
	"github.com/fymd/personal-assistant/backend/internal/membership"
	"github.com/fymd/personal-assistant/backend/internal/memo"
	"github.com/fymd/personal-assistant/backend/internal/ops"
)

func main() {
	cfg := config.Load()

	isWeakSecret := cfg.JWTSecret == "" || cfg.JWTSecret == "change-me-in-production" || len(cfg.JWTSecret) < 16
	if isWeakSecret {
		if cfg.IsProd() {
			log.Fatalf("FATAL: JWT_SECRET is missing, default, or too short (<16 chars) in production")
		}
		log.Printf("WARNING: JWT_SECRET is weak or default; set a strong secret (>=16 chars) in production")
	}

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()
	log.Printf("SQLite ready: %s", cfg.DBPath)

	smsProvider, err := sms.NewProvider(cfg)
	if err != nil {
		log.Fatalf("sms provider: %v", err)
	}
	log.Printf("SMS provider: %s", smsProvider.Name())

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	fixedCode := ""
	if smsProvider.Name() == "mock" {
		fixedCode = cfg.SMSFixedCode
	}
	authSvc := auth.NewService(database, cfg.JWTSecret, smsProvider, fixedCode)
	authHandler := auth.NewHandler(authSvc)
	mux.HandleFunc("/api/v1/auth/send-code", authHandler.SendCode)
	mux.HandleFunc("/api/v1/auth/login", authHandler.Login)

	memoStore := memo.NewStore(database)
	memoHandler := memo.NewHandler(memoStore, authSvc)
	mux.Handle("/api/v1/memos", memoHandler)
	mux.Handle("/api/v1/memos/", memoHandler)

	memStore := membership.NewStore(database)
	memHandler := membership.NewHandler(memStore, authSvc, !cfg.IsProd())
	mux.Handle("/api/v1/membership", memHandler)
	mux.Handle("/api/v1/membership/", memHandler)

	opsStore := ops.NewStore(database)
	opsHandler := ops.NewHandler(opsStore, authSvc)
	mux.Handle("/api/v1/ops/", opsHandler)
	mux.Handle("/api/v1/ops", opsHandler)

	aiClient := ai.NewClient(cfg.AIAPIKey, cfg.AIBaseURL, cfg.AIModel)
	aiHandler := ai.NewHandler(aiClient, authSvc)
	mux.HandleFunc("/api/v1/ai/chat", aiHandler.Chat)
	if aiClient.Enabled() {
		log.Printf("AI: enabled model=%s base=%s", cfg.AIModel, cfg.AIBaseURL)
	} else {
		log.Printf("AI: mock mode (set AI_API_KEY to enable cloud API)")
	}

	// Web 静态资源（Issue #5）
	if webDir := resolveWebDir(); webDir != "" {
		fs := http.FileServer(http.Dir(webDir))
		mux.Handle("/", spaFallback(webDir, fs))
		log.Printf("Web UI:     serving %s at /", webDir)
	} else {
		log.Printf("Web UI:     not found (set WEB_STATIC_DIR or place web/ next to backend)")
	}

	addr := ":" + cfg.ServerPort
	log.Printf("Personal Assistant backend starting on %s (env=%s)", addr, cfg.AppEnv)
	log.Printf("Auth:        POST /api/v1/auth/send-code , POST /api/v1/auth/login (JWT)")
	log.Printf("Memos:       GET/POST /api/v1/memos")
	log.Printf("Membership:  GET /api/v1/membership")
	log.Printf("Ops RD:      GET/POST /api/v1/ops/remote-desktop")
	log.Printf("AI:          POST /api/v1/ai/chat")
	if smsProvider.Name() == "mock" {
		log.Printf("Dev SMS: mock (fixed code from SMS_FIXED_CODE or random if empty)")
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpx.RecoverMiddleware(httpx.CORSMiddleware(cfg.CORSAllowOrigin, mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      65 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func resolveWebDir() string {
	if d := os.Getenv("WEB_STATIC_DIR"); d != "" {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
		log.Printf("WEB_STATIC_DIR=%s not usable", d)
		return ""
	}
	candidates := []string{
		"../web",
		"../../web",
		"web",
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append([]string{
			filepath.Join(wd, "../web"),
			filepath.Join(wd, "../../web"),
			filepath.Join(wd, "web"),
		}, candidates...)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}

// spaFallback：API 以外的路径回退到 index.html；未匹配的 /api/* 返回 404 JSON
func spaFallback(webDir string, fs http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
			return
		}
		cleanPath := filepath.Clean("/" + r.URL.Path)
		target := filepath.Join(webDir, cleanPath)
		if rel, err := filepath.Rel(webDir, target); err == nil && !strings.HasPrefix(rel, "..") {
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})
}
