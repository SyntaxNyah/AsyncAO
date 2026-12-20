package uikit

import "testing"

type navigationTestScreen int

const (
	navigationTestLobby navigationTestScreen = iota
	navigationTestSettings
	navigationTestAbout
)

func TestNavigationSameScreenKeepsPrevious(t *testing.T) {
	nav := NewNavigation(navigationTestLobby)
	if !nav.Go(navigationTestSettings) {
		t.Fatal("first navigation did not change the screen")
	}
	if nav.Go(navigationTestSettings) {
		t.Fatal("selecting the current screen reported a transition")
	}
	if !nav.Back() {
		t.Fatal("Back after a same-screen selection had no return target")
	}
	if got := nav.Current(); got != navigationTestLobby {
		t.Fatalf("Back after a same-screen selection = %v, want lobby", got)
	}
	if !nav.Go(navigationTestSettings) {
		t.Fatal("navigation back to settings did not change the screen")
	}
	if !nav.Go(navigationTestAbout) {
		t.Fatal("navigation to a new screen did not change the screen")
	}
	if !nav.Back() {
		t.Fatal("Back after a second navigation had no return target")
	}
	if got := nav.Current(); got != navigationTestSettings {
		t.Fatalf("Back after a second navigation = %v, want settings", got)
	}
}

func TestNavigationBackConsumesPrevious(t *testing.T) {
	nav := NewNavigation(navigationTestLobby)
	nav.Go(navigationTestSettings)
	if !nav.Back() {
		t.Fatal("Back with a previous screen did not navigate")
	}
	if got := nav.Current(); got != navigationTestLobby {
		t.Fatalf("current after Back = %v, want lobby", got)
	}
	if nav.Back() {
		t.Fatal("Back without a previous screen reported a transition")
	}
	if got := nav.Current(); got != navigationTestLobby {
		t.Fatalf("Back without a previous screen changed current to %v", got)
	}
}

func TestNavigationZeroValueStartsOnFirstGo(t *testing.T) {
	var nav Navigation[navigationTestScreen]
	if !nav.Go(navigationTestLobby) {
		t.Fatal("first Go on the zero value did not initialize the current screen")
	}
	if nav.Back() {
		t.Fatal("first Go invented a previous screen")
	}
	if got := nav.Current(); got != navigationTestLobby {
		t.Fatalf("Back after the first Go changed current to %v", got)
	}
}
