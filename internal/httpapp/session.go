package httpapp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

// demoSession returns a one-way session identifier for database scoping. The
// browser receives only the random token; its SHA-256 digest is what persists.
func demoSession(w http.ResponseWriter, r *http.Request) (string, error) {
	const cookieName = "it_support_demo"
	cookie, err := r.Cookie(cookieName)
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return "", err
	}
	token := ""
	if cookie != nil {
		token = cookie.Value
	}
	if token == "" {
		bytes := make([]byte, 24)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		token = base64.RawURLEncoding.EncodeToString(bytes)
		http.SetCookie(w, &http.Cookie{
			Name: cookieName, Value: token, Path: "/", MaxAge: 86400,
			HttpOnly: true, SameSite: http.SameSiteLaxMode,
			Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
		})
	}
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:]), nil
}

func demoTicketID() (string, error) {
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "DEMO-" + strings.ToUpper(hex.EncodeToString(bytes)), nil
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Provider connections are explicit because the AI conversation runs in
		// the browser; all scripts, styles, images, and forms remain same-origin.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self' https://api.anthropic.com https://api.openai.com https://openrouter.ai http://localhost:11434; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
