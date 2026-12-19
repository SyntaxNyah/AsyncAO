package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestRouteIncomingPM: a received PM via the server-attributed path (Nyathena /
// Athena "[PM] [UID n] name") lands in the sender's DM thread as a not-from-me
// line, with any hidden AsyncAO control frame stripped from the shown text.
func TestRouteIncomingPM(t *testing.T) {
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatalf("config.New: %v", err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}})
	a.activeState().serverKey = "s"

	body := "hey there" + courtroom.WireMessage{Kind: courtroom.MsgDM}.EncodeMarker()
	a.routeIncomingPM(0, "Phoenix", body)
	got := a.logs().PM("phoenix")
	if len(got) != 1 || got[0].FromMe || got[0].Text != "hey there" {
		t.Errorf("routeIncomingPM recorded wrong: %+v", got)
	}
}
