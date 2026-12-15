package tab

import "testing"

func TestPromptsZeroValue(t *testing.T) {
	var p Prompts
	if p.Shown() {
		t.Error("zero Prompts is shown, want closed")
	}
	if p.User() != "" || p.Pass() != "" || p.AutoLogin() {
		t.Errorf("zero Prompts fields = %q/%q/%v, want empty", p.User(), p.Pass(), p.AutoLogin())
	}
	user, pass, auto := p.Credentials()
	if user != "" || pass != "" || auto {
		t.Errorf("zero Prompts credentials = %q/%q/%v, want empty", user, pass, auto)
	}
	if p.CanLogin() {
		t.Error("zero Prompts can log in, want no")
	}
}

func TestPromptsShowHide(t *testing.T) {
	var p Prompts
	p.Hide()
	if p.Shown() {
		t.Error("Hide on a closed dialog opened it")
	}
	p.Load("mod", "secret", true)
	if p.Shown() {
		t.Error("Load opened the dialog, want it closed")
	}
	p.Show()
	if !p.Shown() {
		t.Error("Show left the dialog closed")
	}
	p.Show()
	if !p.Shown() {
		t.Error("second Show closed the dialog")
	}
	p.Hide()
	if p.Shown() {
		t.Error("Hide left the dialog open")
	}
	if p.User() != "mod" || p.Pass() != "secret" || !p.AutoLogin() {
		t.Errorf("Hide changed the fields to %q/%q/%v, want them kept", p.User(), p.Pass(), p.AutoLogin())
	}
	p.Show()
	if !p.Shown() || p.User() != "mod" || p.Pass() != "secret" || !p.AutoLogin() {
		t.Error("Show after Hide changed the dialog or its input")
	}
}

func TestPromptsFieldUpdates(t *testing.T) {
	tests := []struct {
		name     string
		apply    func(*Prompts)
		wantUser string
		wantPass string
		wantAuto bool
	}{
		{"set user keeps the rest", func(p *Prompts) { p.SetUser("maya") }, "maya", "oldpass", true},
		{"set pass keeps the rest", func(p *Prompts) { p.SetPass("newpass") }, "mod", "newpass", true},
		{"clear auto keeps the rest", func(p *Prompts) { p.SetAutoLogin(false) }, "mod", "oldpass", false},
		{"clear user keeps the rest", func(p *Prompts) { p.SetUser("") }, "", "oldpass", true},
		{"set all three", func(p *Prompts) { p.SetUser("maya"); p.SetPass("pw"); p.SetAutoLogin(false) }, "maya", "pw", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var p Prompts
			p.Load("mod", "oldpass", true)
			tc.apply(&p)
			if p.User() != tc.wantUser || p.Pass() != tc.wantPass || p.AutoLogin() != tc.wantAuto {
				t.Errorf("after update = %q/%q/%v, want %q/%q/%v", p.User(), p.Pass(), p.AutoLogin(), tc.wantUser, tc.wantPass, tc.wantAuto)
			}
		})
	}
}

func TestPromptsCredentials(t *testing.T) {
	tests := []struct {
		name     string
		user     string
		pass     string
		auto     bool
		wantUser string
		wantPass string
		wantAuto bool
	}{
		{"no credentials", "", "", false, "", "", false},
		{"plain save", "mod", "secret", false, "mod", "secret", false},
		{"auto with a username", "mod", "secret", true, "mod", "secret", true},
		{"auto without a username", "", "secret", true, "", "secret", false},
		{"blank username forces auto off", "   ", "secret", true, "", "secret", false},
		{"username trimmed", "  mod  ", "secret", true, "mod", "secret", true},
		{"password not trimmed", "mod", " secret ", false, "mod", " secret ", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var p Prompts
			p.Load(tc.user, tc.pass, tc.auto)
			user, pass, auto := p.Credentials()
			if user != tc.wantUser || pass != tc.wantPass || auto != tc.wantAuto {
				t.Errorf("Credentials = %q/%q/%v, want %q/%q/%v", user, pass, auto, tc.wantUser, tc.wantPass, tc.wantAuto)
			}
			if p.User() != tc.user || p.Pass() != tc.pass || p.AutoLogin() != tc.auto {
				t.Errorf("Credentials changed the fields to %q/%q/%v, want %q/%q/%v", p.User(), p.Pass(), p.AutoLogin(), tc.user, tc.pass, tc.auto)
			}
		})
	}
}

func TestPromptsCanLogin(t *testing.T) {
	tests := []struct {
		name string
		user string
		pass string
		want bool
	}{
		{"empty everything", "", "", false},
		{"blank username", "   ", "secret", false},
		{"username without a password", "mod", "", true},
		{"username with a password", "mod", "secret", true},
		{"username surrounded by space", " mod ", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var p Prompts
			p.Load(tc.user, tc.pass, false)
			if got := p.CanLogin(); got != tc.want {
				t.Errorf("CanLogin = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPromptsClearingUsernameTurnsAutoOffOnSave(t *testing.T) {
	var p Prompts
	p.Load("mod", "secret", true)
	p.SetUser("")
	if !p.AutoLogin() {
		t.Error("clearing the username unticked the checkbox immediately, want the tick kept until Save")
	}
	user, pass, auto := p.Credentials()
	if user != "" || pass != "secret" || auto {
		t.Errorf("Credentials after clearing the username = %q/%q/%v, want empty/secret/false", user, pass, auto)
	}
	if p.CanLogin() {
		t.Error("CanLogin after clearing the username = true, want false")
	}
}

func TestPromptsTabsDoNotShareInput(t *testing.T) {
	var first, second Prompts
	first.Load("alice", "a-pass", true)
	first.Show()
	second.Load("bob", "", false)
	if second.Shown() {
		t.Error("loading the second tab's credentials opened its dialog")
	}
	if second.User() != "bob" || second.Pass() != "" || second.AutoLogin() {
		t.Errorf("second tab = %q/%q/%v, want bob/empty/false", second.User(), second.Pass(), second.AutoLogin())
	}
	if first.User() != "alice" || first.Pass() != "a-pass" || !first.AutoLogin() || !first.Shown() {
		t.Errorf("first tab = %q/%q/%v shown=%v, want alice/a-pass/true shown", first.User(), first.Pass(), first.AutoLogin(), first.Shown())
	}
	second.SetUser("carol")
	if first.User() != "alice" {
		t.Errorf("first tab username = %q after editing the second, want alice", first.User())
	}
}

func TestPromptsLoadReplacesTypedInput(t *testing.T) {
	var p Prompts
	p.Load("alice", "a-pass", true)
	p.Show()
	p.Load("bob", "", false)
	if !p.Shown() {
		t.Error("Load closed the open dialog, want it kept open")
	}
	if p.User() != "bob" || p.Pass() != "" || p.AutoLogin() {
		t.Errorf("after loading another server = %q/%q/%v, want bob/empty/false", p.User(), p.Pass(), p.AutoLogin())
	}
	p.SetPass("typed")
	p.Load("", "", false)
	if p.User() != "" || p.Pass() != "" || p.AutoLogin() {
		t.Errorf("after loading empty credentials = %q/%q/%v, want empty", p.User(), p.Pass(), p.AutoLogin())
	}
	if p.CanLogin() {
		t.Error("CanLogin after loading empty credentials = true, want false")
	}
}
