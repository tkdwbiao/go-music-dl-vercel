package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/guohuiyuan/go-music-dl/core"
	"github.com/guohuiyuan/go-music-dl/internal/web"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Only application data lives in PostgreSQL. Files and their local index
	// and download queue still belong to the current instance.
	workDir, err := os.MkdirTemp("", "go-music-dl-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(workDir)
	if err := os.Chdir(workDir); err != nil {
		log.Fatal(err)
	}
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" && os.Getenv("VERCEL_ENV") == "production" {
		log.Fatal("DATABASE_URL is required in production")
	}
	if dsn != "" {
		key := os.Getenv("MUSIC_DL_COOKIE_ENCRYPTION_KEY")
		if len(key) < 32 {
			log.Fatal("MUSIC_DL_COOKIE_ENCRYPTION_KEY must contain at least 32 bytes")
		}
		if err := core.OpenPostgresStore(dsn, key); err != nil {
			log.Fatal(err)
		}
	}
	if err := initializeAdministrator(dsn != ""); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	web.StartWithOptions(port, web.StartOptions{WrapHandler: preventSharedCaching})
}

func initializeAdministrator(persistent bool) error {
	if persistent {
		settings, err := core.GetWebAuthSettings()
		if err != nil {
			return err
		}
		if settings.Username != "" && settings.PasswordHash != "" && settings.SessionSecret != "" {
			return nil
		}
	}
	username := strings.TrimSpace(os.Getenv("MUSIC_DL_ADMIN_USERNAME"))
	password := os.Getenv("MUSIC_DL_SITE_PASSWORD")
	sessionSecret := os.Getenv("MUSIC_DL_ADMIN_SESSION_SECRET")
	if username == "" || password == "" || sessionSecret == "" {
		return errors.New("administrator is not initialized: set the administrator bootstrap variables")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := core.WebAuthSettings{
		Username:      username,
		PasswordHash:  string(hash),
		SessionSecret: sessionSecret,
	}
	if persistent {
		return core.InitializeHostedAdmin(admin)
	}
	if err := core.SaveWebAuthSettings(admin); err != nil {
		return err
	}
	settings := core.GetWebSettings()
	settings.RequireAuth = true
	return core.SaveWebSettings(settings)
}

func preventSharedCaching(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Vercel-CDN-Cache-Control", "no-store")
		if r.URL.Path == "/site-login" && r.Method == http.MethodGet {
			http.Redirect(w, r, web.DefaultRoutePrefix+"/login", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}
