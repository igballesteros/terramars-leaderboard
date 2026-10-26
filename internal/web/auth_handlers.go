package web

import (
	"log"
	"net/http"
	"time"

	"terramars-leaderboard/internal/store"
)

// sessionCookie is the name of the cookie that holds the session token.
const sessionCookie = "session"

// loginPage shows an empty login form.
func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "login_page.tmpl", LoginPage{Title: "Admin login"})
}

// login checks the submitted username and password. If they're right, it
// starts a session, puts its token in a cookie and sends the admin to the
// add-match form.
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")

	adminID, ok, err := s.store.CheckAdminLogin(r.Context(), username, password)
	if err != nil {
		log.Printf("check admin login: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if !ok {
		// Same message for a wrong username and a wrong password, so the
		// page doesn't reveal which usernames exist.
		page := LoginPage{
			Title:    "Admin login",
			Username: username,
			Problem:  "Wrong username or password.",
		}
		render(w, http.StatusUnprocessableEntity, "login_page.tmpl", page)
		return
	}

	token, err := s.store.CreateSession(r.Context(), adminID, time.Now())
	if err != nil {
		log.Printf("create session: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",                                // sent with every page on this site
		MaxAge:   int(store.SessionLength.Seconds()), // the browser forgets it after 7 days
		HttpOnly: true,                               // JavaScript can't read it
		SameSite: http.SameSiteLaxMode,               // not sent with POSTs from other sites
		// Secure (send only over HTTPS) is left off for now so login works on
		// http://localhost; it should be turned on once the site is deployed.
	})

	http.Redirect(w, r, "/admin/matches/new", http.StatusSeeOther)
}

// requireAdmin wraps a handler so it only runs for a logged-in admin. Anyone
// else (no cookie, an unknown token, or an expired session) is sent to the
// login page instead.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			// The only error r.Cookie returns is "no such cookie".
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}

		valid, err := s.store.SessionValid(r.Context(), cookie.Value, time.Now())
		if err != nil {
			log.Printf("check session: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if !valid {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}

// logout ends the session: it deletes it from the database and tells the
// browser to drop the cookie. Logging out when not logged in is harmless.
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookie)
	if err == nil {
		err = s.store.DeleteSession(r.Context(), cookie.Value)
		if err != nil {
			log.Printf("delete session: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	// A cookie with the same name and path and MaxAge < 0 makes the browser
	// delete it right away.
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}
