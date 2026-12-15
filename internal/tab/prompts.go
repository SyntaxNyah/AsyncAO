package tab

import "strings"

// Prompts is one tab's login dialog state: whether it is shown and what the player typed in its username,
// password and auto-login fields. The zero value is a closed dialog with empty fields; saved credentials stay in
// config.Prefs, keyed by server address, and are loaded in with Load and handed back through Credentials.
type Prompts struct {
	shown bool
	user  string
	pass  string
	auto  bool
}

// Shown reports whether the login dialog is open.
func (p *Prompts) Shown() bool { return p.shown }

// Show opens the login dialog with the input it already holds.
func (p *Prompts) Show() { p.shown = true }

// Hide closes the login dialog and keeps the typed input, as Cancel and the close button do.
func (p *Prompts) Hide() { p.shown = false }

// Load replaces the edit fields with a server's saved credentials without opening the dialog, so another server's
// typed input never lingers.
func (p *Prompts) Load(user, pass string, autoLogin bool) {
	p.user, p.pass, p.auto = user, pass, autoLogin
}

// User returns the username field's current text.
func (p *Prompts) User() string { return p.user }

// Pass returns the password field's current text.
func (p *Prompts) Pass() string { return p.pass }

// AutoLogin reports whether the auto-login checkbox is ticked.
func (p *Prompts) AutoLogin() bool { return p.auto }

// SetUser replaces the username field's text.
func (p *Prompts) SetUser(user string) { p.user = user }

// SetPass replaces the password field's text.
func (p *Prompts) SetPass(pass string) { p.pass = pass }

// SetAutoLogin ticks or clears the auto-login checkbox.
func (p *Prompts) SetAutoLogin(autoLogin bool) { p.auto = autoLogin }

// Credentials returns what the Save buttons persist — the username trimmed of surrounding space, the password
// unchanged, and auto-login only when a username remains — and leaves the edit fields as typed.
func (p *Prompts) Credentials() (user, pass string, autoLogin bool) {
	user = strings.TrimSpace(p.user)
	return user, p.pass, p.auto && user != ""
}

// CanLogin reports whether the login flow may be sent: it needs a non-blank username.
func (p *Prompts) CanLogin() bool { return strings.TrimSpace(p.user) != "" }
