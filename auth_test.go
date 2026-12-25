package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postLogin(a *Auth, password, proto string) *httptest.ResponseRecorder {
	form := url.Values{"password": {password}}
	r := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Forwarded-Proto", proto)
	w := httptest.NewRecorder()
	a.login(w, r)
	return w
}

func TestLoginWrongPassword(t *testing.T) {
	for _, password := range []string{"", "wrong"} {
		w := postLogin(newAuth("test-password"), password, "http")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("password %q: got status %d, want 401", password, w.Code)
		}
		if len(w.Result().Cookies()) != 0 {
			t.Errorf("password %q: got a cookie, want none", password)
		}
	}
}

func TestLoginCorrectPassword(t *testing.T) {
	for _, proto := range []string{"http", "https"} {
		w := postLogin(newAuth("test-password"), "test-password", proto)
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
			t.Fatalf("got %d to %q, want 303 to /", w.Code, w.Header().Get("Location"))
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("got %d cookies, want 1", len(cookies))
		}
		c := cookies[0]
		if c.Name != "session" || c.MaxAge != 30*24*60*60 || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Errorf("wrong cookie settings: %v", c)
		}
		if c.Secure != (proto == "https") {
			t.Errorf("%s: got Secure=%v", proto, c.Secure)
		}

		// A new Auth stands in for a server restart.
		if code := getWithCookie(newAuth("test-password"), "/", c).Code; code != http.StatusOK {
			t.Errorf("after restart: got status %d, want 200", code)
		}
		if code := getWithCookie(newAuth("new-password"), "/", c).Code; code != http.StatusSeeOther {
			t.Errorf("after password change: got status %d, want 303", code)
		}
	}
}

func TestLoginBodyTooLarge(t *testing.T) {
	w := postLogin(newAuth("test-password"), strings.Repeat("a", maxLoginBytes), "http")
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("got status %d, want 413", w.Code)
	}
}

func getWithCookie(a *Auth, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	newMux(a, newRoom()).ServeHTTP(w, r)
	return w
}

func TestPagesNeedLogin(t *testing.T) {
	forged := &http.Cookie{Name: "session", Value: "forged"}
	for _, path := range []string{"/", "/ws"} {
		for _, cookie := range []*http.Cookie{nil, forged} {
			w := getWithCookie(newAuth("test-password"), path, cookie)
			if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
				t.Errorf("%s with cookie %v: got %d to %q, want 303 to /login", path, cookie, w.Code, w.Header().Get("Location"))
			}
		}
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	w := httptest.NewRecorder()
	newMux(newAuth("test-password"), newRoom()).ServeHTTP(w, httptest.NewRequest("POST", "/logout", nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Errorf("got %d to %q, want 303 to /login", w.Code, w.Header().Get("Location"))
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "session" || cookies[0].Path != "/" || cookies[0].MaxAge >= 0 {
		t.Errorf("got cookies %v, want an expired session cookie", cookies)
	}
}
