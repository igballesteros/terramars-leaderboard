package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// newTestServerWithAdmin is newTestServer plus an admin "boss" / "secret".
func newTestServerWithAdmin(t *testing.T) *Server {
	t.Helper()

	s := newTestServer(t)
	if err := s.store.EnsureAdmin(context.Background(), "boss", "secret"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	return s
}

// newLoggedInServer is newTestServerWithAdmin plus a session cookie for that
// admin, to send with requests to the admin pages.
func newLoggedInServer(t *testing.T) (*Server, *http.Cookie) {
	t.Helper()

	s := newTestServerWithAdmin(t)
	ctx := context.Background()
	adminID, ok, err := s.store.CheckAdminLogin(ctx, "boss", "secret")
	if err != nil || !ok {
		t.Fatalf("CheckAdminLogin: ok=%v err=%v", ok, err)
	}
	token, err := s.store.CreateSession(ctx, adminID, time.Now())
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return s, &http.Cookie{Name: sessionCookie, Value: token}
}

func TestLoginPage(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer(t).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/login", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`action="/admin/login"`, `name="username"`, `type="password"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestLoginSuccess(t *testing.T) {
	s := newTestServerWithAdmin(t)

	rec := postForm(t, s.Routes(), "/admin/login", url.Values{
		"username": {"boss"},
		"password": {"secret"},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303; body: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/admin/matches" {
		t.Errorf("redirected to %q, want /admin/matches", got)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookie {
		t.Fatalf("got cookies %v, want one %q cookie", cookies, sessionCookie)
	}
	cookie := cookies[0]
	if !cookie.HttpOnly {
		t.Errorf("cookie is not HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie SameSite = %v, want Lax", cookie.SameSite)
	}

	// The token in the cookie is a real, valid session.
	valid, err := s.store.SessionValid(context.Background(), cookie.Value, time.Now())
	if err != nil {
		t.Fatalf("SessionValid: %v", err)
	}
	if !valid {
		t.Errorf("the cookie's token is not a valid session")
	}
}

func TestLoginFailure(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
	}{
		{"wrong password", "boss", "nope"},
		{"unknown username", "nobody", "secret"},
		{"empty form", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServerWithAdmin(t)

			rec := postForm(t, s.Routes(), "/admin/login", url.Values{
				"username": {tt.username},
				"password": {tt.password},
			})

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("got status %d, want 422", rec.Code)
			}
			if cookies := rec.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("got cookies %v, want none", cookies)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Wrong username or password.") {
				t.Errorf("body missing the error message")
			}
			// The username is kept in the form; the password never is.
			if tt.username != "" && !strings.Contains(body, `value="`+tt.username+`"`) {
				t.Errorf("body doesn't keep the typed username %q", tt.username)
			}
			if tt.password != "" && strings.Contains(body, tt.password) {
				t.Errorf("body contains the typed password")
			}
		})
	}
}

func TestAdminPagesRequireLogin(t *testing.T) {
	s, goodCookie := newLoggedInServer(t)
	routes := s.Routes()

	// A session that was valid once but has expired: created 8 days ago.
	adminID, _, err := s.store.CheckAdminLogin(context.Background(), "boss", "secret")
	if err != nil {
		t.Fatal(err)
	}
	oldToken, err := s.store.CreateSession(context.Background(), adminID, time.Now().Add(-8*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	cookies := []struct {
		name   string
		cookie *http.Cookie // nil means no cookie at all
	}{
		{"no cookie", nil},
		{"made-up token", &http.Cookie{Name: sessionCookie, Value: "not-a-real-token"}},
		{"expired session", &http.Cookie{Name: sessionCookie, Value: oldToken}},
		{"right token, wrong cookie name", &http.Cookie{Name: "other", Value: goodCookie.Value}},
	}
	requests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/admin/matches"},
		{http.MethodGet, "/admin/matches/new"},
		{http.MethodPost, "/admin/matches"},
		{http.MethodGet, "/admin/matches/1/edit"},
		{http.MethodPost, "/admin/matches/1"},
		{http.MethodPost, "/admin/matches/1/delete"},
	}

	for _, c := range cookies {
		for _, rq := range requests {
			t.Run(c.name+" "+rq.method+" "+rq.path, func(t *testing.T) {
				req := httptest.NewRequest(rq.method, rq.path, nil)
				if c.cookie != nil {
					req.AddCookie(c.cookie)
				}
				rec := httptest.NewRecorder()
				routes.ServeHTTP(rec, req)

				if rec.Code != http.StatusSeeOther {
					t.Fatalf("got status %d, want 303", rec.Code)
				}
				if got := rec.Header().Get("Location"); got != "/admin/login" {
					t.Errorf("redirected to %q, want /admin/login", got)
				}
			})
		}
	}

	// Nothing was saved by the rejected POSTs.
	data, err := s.store.LoadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Matches) != 4 {
		t.Errorf("got %d matches, want the 4 fixture ones", len(data.Matches))
	}
}

func TestLoginThenOpenAdminPage(t *testing.T) {
	s := newTestServerWithAdmin(t)
	routes := s.Routes()

	// Log in like a browser, then send back the cookie we were given.
	login := postForm(t, routes, "/admin/login", url.Values{"username": {"boss"}, "password": {"secret"}})
	cookies := login.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies from login, want 1", len(cookies))
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/matches/new", nil)
	req.AddCookie(cookies[0])
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	rec := postForm(t, routes, "/admin/logout", url.Values{}, cookie)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/admin/login" {
		t.Errorf("redirected to %q, want /admin/login", got)
	}

	// The browser is told to delete the cookie (MaxAge < 0 shows up as "Max-Age=0").
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookie || cookies[0].MaxAge >= 0 {
		t.Errorf("got cookies %v, want %q with MaxAge < 0", cookies, sessionCookie)
	}

	// The session is gone from the database, so the old cookie no longer works
	// even if someone kept a copy of it.
	valid, err := s.store.SessionValid(context.Background(), cookie.Value, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if valid {
		t.Errorf("session is still valid after logout")
	}
	req := httptest.NewRequest(http.MethodGet, "/admin/matches/new", nil)
	req.AddCookie(cookie)
	page := httptest.NewRecorder()
	routes.ServeHTTP(page, req)
	if page.Code != http.StatusSeeOther {
		t.Errorf("old cookie still opens the admin page: status %d", page.Code)
	}
}

func TestLogoutWhenNotLoggedIn(t *testing.T) {
	rec := postForm(t, newTestServer(t).Routes(), "/admin/logout", url.Values{})

	if rec.Code != http.StatusSeeOther {
		t.Errorf("got status %d, want 303", rec.Code)
	}
}

func TestAddMatchPageHasLogoutButton(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	req := httptest.NewRequest(http.MethodGet, "/admin/matches/new", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), `action="/admin/logout"`) {
		t.Errorf("add-match page has no logout form")
	}
}

func TestCrossOriginProtection(t *testing.T) {
	// httptest requests go to Host "example.com", so that is "our" site here.
	tests := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		// Browsers send Sec-Fetch-Site on every request.
		{"browser, same site", map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusSeeOther},
		{"browser, other site", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		// Older browsers only send Origin, which is compared with Host.
		{"Origin matches", map[string]string{"Origin": "http://example.com"}, http.StatusSeeOther},
		{"Origin is another site", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		// No headers at all: not a browser (e.g. curl), so there's no cookie to misuse.
		{"no headers", nil, http.StatusSeeOther},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, cookie := newLoggedInServer(t)

			values := matchForm("2026-05-05",
				[5]string{"Saitama", "", "", "70", "10"},
				[5]string{"Uchiha", "", "", "60", "5"})
			req := httptest.NewRequest(http.MethodPost, "/admin/matches", strings.NewReader(values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			s.Routes().ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
