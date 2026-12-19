package ui

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const settingsTestW, settingsTestH = int32(960), int32(640)

// settingsApp shows the settings window on a server that answered with these settings of the area.
func settingsApp(t *testing.T, sent *[]string, settings ...string) *App {
	t.Helper()
	a, cleanup := stageThemedCourtroom(t)
	t.Cleanup(cleanup)
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		*sent = append(*sent, p.String())
		return nil
	}, "hdid")
	a.activeState().sess.HandlePacket(protocol.NewPacket("FL", protocol.FeatureCommandPackets, protocol.FeatureSettingsList))
	a.activeState().sess.HandlePacket(protocol.NewPacket("DONE"))
	a.toggleServerSettings()
	settingsFrame(a, -1, -1, false)
	a.activeState().sess.HandlePacket(protocol.NewPacket("STL", "", `{"page":"area","title":"This area"}`, `{"page":"server","title":"Server"}`))
	settingsFrame(a, -1, -1, false)
	a.activeState().sess.HandlePacket(protocol.NewPacket("STL", append([]string{"area"}, settings...)...))
	settingsFrame(a, -1, -1, false)
	return a
}

func settingsFrame(a *App, x, y int32, down bool) {
	widgetFrame(a.ctx, x, y, down)
	a.drawServerSettings(settingsTestW, settingsTestH)
}

// settingNamed finds a setting and where its row is in the window.
func settingNamed(t *testing.T, a *App, name string) (settingItem, settingBlock) {
	t.Helper()
	for _, b := range a.activeScreen().srvSettings.form.blocks {
		if b.item.s != nil && b.item.s.Name == name {
			return b.item, b
		}
	}
	t.Fatalf("%q does not show", name)
	return settingItem{}, settingBlock{}
}

// clickSettingControl clicks the middle of the control at the right of a row.
func clickSettingControl(t *testing.T, a *App, name string) {
	t.Helper()
	item, b := settingNamed(t, a, name)
	_, r, _ := toolRects(settingsTestW, settingsTestH)
	x := r.X + setPad + a.activeScreen().srvSettings.form.width - setCardPad - a.settingControlW(item.s)/2
	y := r.Y + b.y - a.activeScreen().srvSettings.scroll + b.h/2
	settingsFrame(a, x, y, true)
	settingsFrame(a, x, y, false)
}

func TestSettingsWindowSendsCommands(t *testing.T) {
	var sent []string
	a := settingsApp(t, &sent,
		`{"name":"shouts","type":"yes_no","value":"yes","command":["toggle_shouts"]}`,
		`{"name":"music","type":"yes_no","value":"yes","refusal":"Only a CM can."}`,
		`{"name":"document","type":"url","value":"","command":["doc"]}`,
		`{"name":"limit","type":"number","value":"5","max":6,"command":["limit"]}`,
	)
	for _, page := range []string{"STL#%", "STL#area#%"} {
		if !slices.Contains(sent, page) {
			t.Errorf("did not ask with %s: %q", page, sent)
		}
	}
	sent = nil
	name := a.oocNameOrDefault()
	clickSettingControl(t, a, "shouts")
	if want := []string{"CMD#" + name + "#toggle_shouts#no#%"}; !slices.Equal(sent, want) {
		t.Errorf("the switch sent %q, want %q", sent, want)
	}

	sent = nil
	document, _ := settingNamed(t, a, "document")
	limit, _ := settingNamed(t, a, "limit")
	a.typeSetting(document, "https://case.example")
	a.typeSetting(limit, "7")
	a.saveSettingDrafts()
	if len(sent) != 0 {
		t.Errorf("saved a number that is too high: %q", sent)
	}
	a.typeSetting(limit, "6")
	a.saveSettingDrafts()
	if want := []string{"CMD#" + name + "#doc#https://case.example#%", "CMD#" + name + "#limit#6#%"}; !slices.Equal(sent, want) {
		t.Errorf("Save sent %q, want %q", sent, want)
	}
	if len(a.activeScreen().srvSettings.drafts) != 0 {
		t.Errorf("drafts left: %v", a.activeScreen().srvSettings.drafts)
	}
}

func TestSettingsWindowGroupsAndSearches(t *testing.T) {
	var sent []string
	a := settingsApp(t, &sent,
		`{"name":"song","group":"Music","icon":"note","type":"text","command":["x"]}`,
		`{"name":"shouts","group":"Chat","type":"yes_no","command":["x"]}`,
		`{"name":"jukebox","group":"Music","type":"yes_no","command":["x"]}`,
	)
	shown := func() (names []string) {
		for _, section := range a.shownSections() {
			names = append(names, "="+section.title)
			for _, item := range section.items {
				names = append(names, item.s.Name)
			}
		}
		return names
	}
	if got, want := shown(), []string{"=Music", "song", "jukebox"}; !slices.Equal(got, want) {
		t.Errorf("shows %q, want %q", got, want)
	}
	if icon := settingSectionIcon(&a.activeScreen().srvSettings.sections[0]); icon != uikit.IconNote {
		t.Errorf("icon %d, want the note", icon)
	}
	a.activeScreen().srvSettings.search = " S"
	if got, want := shown(), []string{"=Music", "song", "jukebox", "=Chat", "shouts"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	a.activeScreen().srvSettings.search = "JUKE"
	if got, want := shown(), []string{"=Music", "jukebox"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestSettingsWindowTellsHowAChangeWent(t *testing.T) {
	var sent []string
	a := settingsApp(t, &sent, `{"name":"shouts","type":"yes_no","value":"yes","command":["toggle_shouts"]}`)
	item := func() settingItem { i, _ := settingNamed(t, a, "shouts"); return i }
	a.sendSetting(item(), courtroom.SettingNo)
	if got, _ := a.settingDraft(item()); got != courtroom.SettingNo {
		t.Errorf("shows %q while the change is under way", got)
	}
	a.pushOOC("Server: You can't do that.", "Server", true)
	a.activeScreen().srvSettings.now = a.activeScreen().srvSettings.now.Add(settingAnswerWait)
	if got, _ := a.settingDraft(item()); got != courtroom.SettingYes {
		t.Errorf("shows %q after a refusal", got)
	}
	if saved, refusal := a.settingNews(item()); saved || refusal != "You can't do that." {
		t.Errorf("says %q, saved %v", refusal, saved)
	}
	a.sendSetting(item(), courtroom.SettingNo)
	a.activeState().sess.HandlePacket(protocol.NewPacket("STL", courtroom.SettingPageArea, `{"name":"shouts","type":"yes_no","value":"no","command":["toggle_shouts"]}`))
	settingsFrame(a, -1, -1, false)
	if saved, refusal := a.settingNews(item()); !saved || refusal != "" {
		t.Errorf("says %q, saved %v", refusal, saved)
	}
}

func TestSettingProblem(t *testing.T) {
	low, high := 1.0, 10.0
	for _, test := range []struct {
		kind       string
		fine, gone []string
	}{
		{courtroom.SettingNumber, []string{"1", " 10"}, []string{"0", "11", "ten", "1.5", ""}},
		{courtroom.SettingDecimal, []string{"1.5"}, []string{"10.1"}},
		{courtroom.SettingTime, []string{"04:30"}, []string{"25:00", "noon"}},
		{courtroom.SettingURL, []string{"https://a.example/b"}, []string{"a.example", "https://", "http://a b"}},
	} {
		s := &courtroom.Setting{Type: test.kind, Min: &low, Max: &high, Command: []string{"x"}}
		for _, value := range test.fine {
			if got := settingProblem(s, value); got != "" {
				t.Errorf("%s %q: %q", test.kind, value, got)
			}
		}
		for _, value := range test.gone {
			if settingProblem(s, value) == "" {
				t.Errorf("%s %q is fine", test.kind, value)
			}
		}
	}
}

func TestStepSetting(t *testing.T) {
	high := 1050.0
	for _, test := range []struct {
		kind, value string
		direction   float64
		want        string
	}{
		{courtroom.SettingNumber, "7", 1, "8"},
		{courtroom.SettingNumber, "120", -1, "110"},
		{courtroom.SettingNumber, "1000", 1, "1050"},
		{courtroom.SettingDecimal, "0.5", 1, "0.6"},
		{courtroom.SettingDecimal, "0.5", -1, "0.4"},
		{courtroom.SettingDecimal, "0.7", 1, "0.8"},
		{courtroom.SettingDecimal, "-0.3", 1, "-0.2"},
	} {
		s := &courtroom.Setting{Type: test.kind, Max: &high}
		if got := stepSetting(s, test.value, test.direction); got != test.want {
			t.Errorf("%s %s by %v: %s, want %s", test.kind, test.value, test.direction, got, test.want)
		}
	}
}

func TestSettingTable(t *testing.T) {
	got := settingTable(`[{"name":"AO2","is_allowed":true},{"name":"webAO"}]`)
	want := [][]string{{"Is allowed", "Name"}, {"Yes", "AO2"}, {"–", "webAO"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("%q, want %q", got, want)
	}
	for _, value := range []string{"", "[]", "{", "5"} {
		if settingTable(value) != nil {
			t.Errorf("%q has rows", value)
		}
	}
}

func TestSettingsWindowLeavesWhatIsGone(t *testing.T) {
	var sent []string
	a := settingsApp(t, &sent, `{"name":"shouts","type":"yes_no","command":["x"]}`)
	a.activeState().sess.HandlePacket(protocol.NewPacket("STL", "server", `{"name":"motd","group":"General","type":"long_text","command":["x"]}`))
	settingsFrame(a, -1, -1, false)
	a.activeScreen().srvSettings.section = "server\nGeneral"
	a.activeState().sess.HandlePacket(protocol.NewPacket("STL", "", `{"page":"area","title":"This area"}`))
	settingsFrame(a, -1, -1, false)
	if i := a.settingSectionIndex(); i < 0 || a.activeScreen().srvSettings.sections[i].page != courtroom.SettingPageArea {
		t.Errorf("still on %q", a.activeScreen().srvSettings.section)
	}
}

// Every type draws, also with the focus in it.
func TestEverySettingTypeDraws(t *testing.T) {
	var sent []string
	var settings []string
	types := []string{"yes_no", "choice", "number", "decimal", "time", "text", "long_text", "url", "color", "list", "table", "unknown"}
	for _, kind := range types {
		settings = append(settings, `{"name":"`+kind+`","type":"`+kind+`","value":"1,2","choices":["a","b"],"command":["x"]}`)
	}
	a := settingsApp(t, &sent, settings...)
	for _, kind := range types {
		item, b := settingNamed(t, a, kind)
		a.ctx.Focus.Set(setFieldID.With(item.key()))
		a.activeScreen().srvSettings.colorOpen = item.key()
		a.activeScreen().srvSettings.scroll = b.y
		settingsFrame(a, -1, -1, false)
	}
	list, _ := settingNamed(t, a, "list")
	a.activeScreen().srvSettings.adding = " three, four"
	a.addListEntry(list, list.s.Value)
	if got, _ := a.settingDraft(list); got != "1,2,three,four" {
		t.Errorf("the list is %q", got)
	}
}
