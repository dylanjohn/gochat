package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"time"
)

const (
	sessionCookie   = "session"
	sessionLifetime = 30 * 24 * time.Hour
	maxLoginBytes   = 4096
)

const loginPage = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>gochat login</title>
  <style>
    :root { color-scheme: light dark; }
    body {
      margin: 0;
      min-height: 100dvh;
      display: grid;
      place-items: center;
      font: 17px/1.4 system-ui, sans-serif;
    }
    form {
      box-sizing: border-box;
      width: 100%;
      max-width: 400px;
      padding: 24px;
      display: grid;
      gap: 12px;
    }
    input, button {
      min-height: 48px;
      padding: 0 16px;
      border-radius: 24px;
      font: inherit;
    }
    input { border: 1px solid light-dark(#bbb, #555); }
    button { border: 0; background: #0b62d6; color: white; }
  </style>
</head>
<body>
  <form method="post" action="/login">
    <input type="password" name="password" placeholder="Password" aria-label="Password" autocomplete="current-password" required autofocus>
    <button>Log in</button>
  </form>
</body>
</html>
`

type Auth struct {
	token string
}

func newAuth(password string) *Auth {
	return &Auth{token: sessionToken(password)}
}

// The token depends only on the password, so logins survive restarts and
// changing the password logs everyone out.
func sessionToken(password string) string {
	mac := hmac.New(sha256.New, []byte(password))
	mac.Write([]byte("gochat session"))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *Auth) showLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, loginPage)
}

func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBytes)
	if err := r.ParseForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Comparing tokens rather than passwords keeps the lengths equal, so
	// timing doesn't reveal the password's length.
	if !a.validToken(sessionToken(r.PostForm.Get("password"))) {
		http.Error(w, "wrong password", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    a.token,
		Path:     "/",
		MaxAge:   int(sessionLifetime.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// Render ends HTTPS at its proxy, so r.TLS is always nil here.
		Secure: r.Header.Get("X-Forwarded-Proto") == "https",
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.Header.Get("X-Forwarded-Proto") == "https",
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *Auth) require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil || !a.validToken(cookie.Value) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (a *Auth) validToken(token string) bool {
	return hmac.Equal([]byte(token), []byte(a.token))
}
