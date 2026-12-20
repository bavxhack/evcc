package server

import (
	"cmp"
	"crypto/rand"
	_ "embed"
	"errors"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/evcc-io/evcc/util/auth"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

const (
	siteCookieName = "evcc_site"
	siteSubject    = "site-access"
	siteSessionTTL = 24 * time.Hour
)

//go:embed site_login.html
var siteLoginHTML string

var siteLoginPage = template.Must(template.New("site-login").Parse(siteLoginHTML))

type siteAccess struct {
	brand   string
	hash    []byte
	key     []byte
	limiter *rate.Limiter
	auth    auth.Auth
}

// ProtectSite enables password access for the dashboard and HTTP services.
// Call before starting the HTTP server. An empty password leaves access open.
func (s *HTTPd) ProtectSite(password, brand string, authObject auth.Auth) error {
	if password == "" {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("invalid sitepassword: password must be at most 72 bytes")
	}

	access := &siteAccess{
		brand: cmp.Or(brand, "evcc"), hash: hash, key: make([]byte, 32),
		limiter: rate.NewLimiter(rate.Limit(2), 5), auth: authObject,
	}
	if _, err := rand.Read(access.key); err != nil {
		return errors.New("failed to initialize site login session key")
	}

	router := s.Router()
	router.HandleFunc("/login", access.login).Methods(http.MethodGet, http.MethodHead, http.MethodPost)
	router.Use(access.requireSession)
	return nil
}

func (a *siteAccess) signedIn(r *http.Request) bool {
	cookie, err := r.Cookie(siteCookieName)
	if err != nil {
		return false
	}

	_, err = jwt.ParseWithClaims(cookie.Value, &jwt.RegisteredClaims{}, func(*jwt.Token) (any, error) {
		return a.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithSubject(siteSubject), jwt.WithExpirationRequired())
	return err == nil
}

func (a *siteAccess) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Cache-Control", "private, no-store")
		if r.URL.Path == "/login" || a.signedIn(r) {
			next.ServeHTTP(w, r)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			if key := apiKeyFromRequest(r); key != "" && a.auth.ValidateApiKey(key) {
				next.ServeHTTP(w, r)
				return
			}
		}

		if r.URL.Path == "/" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			siteRedirect(w, "./login")
			return
		}
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}

func siteRedirect(w http.ResponseWriter, location string) {
	// Relative redirects preserve the installation path behind a reverse proxy.
	w.Header().Set("Location", location)
	w.WriteHeader(http.StatusSeeOther)
}

func (a *siteAccess) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	signedIn := a.signedIn(r)

	if r.Method != http.MethodPost {
		a.renderLogin(w, r, http.StatusOK, signedIn)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	cookie := &http.Cookie{
		Name: siteCookieName, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	}
	if r.PostForm.Get("logout") == "1" {
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		siteRedirect(w, "./login")
		return
	}

	if !a.limiter.Allow() {
		w.Header().Set("Retry-After", "1")
		a.renderLogin(w, r, http.StatusTooManyRequests, false)
		return
	}
	password := r.PostForm.Get("password")
	if len(password) > 72 || bcrypt.CompareHashAndPassword(a.hash, []byte(password)) != nil {
		a.renderLogin(w, r, http.StatusUnauthorized, false)
		return
	}

	cookie.Expires = time.Now().Add(siteSessionTTL)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &jwt.RegisteredClaims{
		Subject: siteSubject, ExpiresAt: jwt.NewNumericDate(cookie.Expires),
	})
	value, err := token.SignedString(a.key)
	if err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}
	cookie.Value = value
	http.SetCookie(w, cookie)
	siteRedirect(w, "./")
}

func (a *siteAccess) renderLogin(w http.ResponseWriter, r *http.Request, status int, signedIn bool) {
	lang := "en"
	title, password, submit, logout, back := "Sign in", "Password", "Sign in", "Sign out", "Dashboard"
	invalid, rateLimited := "Incorrect password.", "Too many attempts. Try again shortly."
	if getPreferredLanguage(r.Header.Get("Accept-Language")) == "de" {
		lang = "de"
		title, password, submit, logout, back = "Anmeldung", "Passwort", "Anmelden", "Abmelden", "Startseite"
		invalid, rateLimited = "Das Passwort ist falsch.", "Zu viele Versuche. Versuche es gleich erneut."
	}

	var message string
	switch status {
	case http.StatusUnauthorized:
		message = invalid
	case http.StatusTooManyRequests:
		message = rateLimited
	}

	w.WriteHeader(status)
	if err := siteLoginPage.Execute(w, struct {
		Brand, Lang, Title, Password, Submit, Logout, Back, Error string
		SignedIn                                                  bool
	}{a.brand, lang, title, password, submit, logout, back, message, signedIn}); err != nil {
		log.DEBUG.Println("failed to write site login page:", err)
	}
}
