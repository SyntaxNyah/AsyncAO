package courtroom

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

func TestSettingsAreAskedForOnce(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureSettingsList)
	if evs := s.HandlePacket(protocol.NewPacket("STL", "area", `{"name":"x"}`)); len(evs) != 0 {
		t.Errorf("a page nobody asked for gave %+v", evs)
	}
	for range 2 {
		s.WatchSettings("")
		s.WatchSettings(SettingPageArea)
	}
	if want := []string{"STL#%", "STL#area#%"}; !slices.Equal(sent, want) {
		t.Fatalf("sent %q, want %q", sent, want)
	}
	s.HandlePacket(protocol.NewPacket("STL", "", `{"page":"area","title":"This area"}`, `{"title":"no name"}`, `not json`))
	if len(s.SettingPages) != 1 || s.SettingPages[0].Title != "This area" {
		t.Errorf("pages %+v", s.SettingPages)
	}
	evs := s.HandlePacket(protocol.NewPacket("STL", "area", `{"name":"side","value":"100% #1"}`))
	if len(evs) != 1 || evs[0].Kind != EventSettingsUpdated || evs[0].Text != "area" {
		t.Errorf("events %+v", evs)
	}
	if got := s.Settings("area"); len(got) != 1 || got[0].Title != "side" || got[0].Value != "100% #1" {
		t.Errorf("settings %+v", got)
	}

	sent = nil
	old := commandSession(&sent)
	old.WatchSettings("")
	if len(sent) != 0 {
		t.Errorf("a server without the feature got %q", sent)
	}
}

func TestSettingCommands(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureSettingsList)
	s.WatchSettings("p")
	s.HandlePacket(protocol.NewPacket("STL", "p",
		`{"name":"text","type":"text","command":["config","server","name"],"commands":{"":["config","server","name","\"\""]}}`,
		`{"name":"switch","type":"yes_no","command":["toggle"]}`,
		`{"name":"refused","type":"yes_no","command":["toggle"],"refusal":"no"}`,
		`{"name":"lock","type":"choice","value":"free","choices":["free","spectatable","locked"],"commands":{"locked":["area_lock"]}}`,
		`{"name":"status","type":"choice","value":"custom","choices":["idle"],"command":["status"]}`,
	))
	settings := s.Settings("p")
	for _, tc := range []struct {
		setting     int
		value, want string
	}{
		{0, "My server", "/config server name My server"},
		{0, "", `/config server name ""`},
		{1, SettingNo, "/toggle no"},
		{1, "", ""},
		{2, SettingNo, ""},
		{3, "locked", "/area_lock"},
		{3, "spectatable", ""},
	} {
		got, ok := settings[tc.setting].CommandFor(tc.value)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s = %q gives %q, %v, want %q", settings[tc.setting].Name, tc.value, got, ok, tc.want)
		}
	}
	if got, want := settings[3].Choices, []string{"free", "locked"}; !slices.Equal(got, want) {
		t.Errorf("lock choices %q, want %q", got, want)
	}
	if got, want := settings[4].Choices, []string{"custom", "idle"}; !slices.Equal(got, want) {
		t.Errorf("status choices %q, want %q", got, want)
	}
}

func TestSettingsAreCapped(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureSettingsList)
	s.WatchSettings("p")
	s.HandlePacket(protocol.NewPacket("STL", append([]string{"p"}, slices.Repeat([]string{`{"name":"x"}`}, settingCap+1)...)...))
	if got := len(s.Settings("p")); got != settingCap {
		t.Errorf("%d settings kept, want %d", got, settingCap)
	}
}
