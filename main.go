package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/guohuiyuan/go-music-dl/core"
	"github.com/guohuiyuan/go-music-dl/internal/web"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	username := strings.TrimSpace(os.Getenv("MUSIC_DL_ADMIN_USERNAME"))
	if username == "" {
		log.Fatal("MUSIC_DL_ADMIN_USERNAME must be set")
	}
	password := os.Getenv("MUSIC_DL_SITE_PASSWORD")
	if password == "" {
		log.Fatal("MUSIC_DL_SITE_PASSWORD must be set")
	}
	sessionSecret := os.Getenv("MUSIC_DL_ADMIN_SESSION_SECRET")
	if sessionSecret == "" {
		log.Fatal("MUSIC_DL_ADMIN_SESSION_SECRET must be set")
	}

	// The deployment filesystem is read-only. Each instance gets its own
	// temporary working directory for SQLite and other relative data paths.
	workDir, err := os.MkdirTemp("", "go-music-dl-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(workDir)
	if err := os.Chdir(workDir); err != nil {
		log.Fatal(err)
	}
	// Every instance starts with the same administrator and signing secret.
	// The upstream login handler can then validate the session on any instance.
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	if err := core.SaveWebAuthSettings(core.WebAuthSettings{
		Username:      username,
		PasswordHash:  string(hash),
		SessionSecret: sessionSecret,
	}); err != nil {
		log.Fatal(err)
	}
	settings := core.GetWebSettings()
	settings.RequireAuth = true
	if err := core.SaveWebSettings(settings); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	web.StartWithOptions(port, web.StartOptions{WrapHandler: preventSharedCaching})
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
