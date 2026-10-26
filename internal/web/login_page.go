package web

// LoginPage is the data for login_page.tmpl.
type LoginPage struct {
	Title    string
	Username string // what was typed, so a failed login doesn't clear it
	Problem  string // empty unless the last login attempt failed
}
