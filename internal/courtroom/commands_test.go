package courtroom

import (
	"slices"
	"strconv"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// commandSession is a session that has joined a server with the given features; sent collects what it sends.
func commandSession(sent *[]string, features ...string) *Session {
	s := NewSession(func(p protocol.Packet) error {
		*sent = append(*sent, p.String())
		return nil
	}, "hdid")
	s.HandlePacket(protocol.NewPacket("FL", features...))
	s.HandlePacket(protocol.NewPacket("DONE"))
	return s
}

func TestSlashCommandsTravelAsTheirOwnPacket(t *testing.T) {
	for _, tc := range []struct{ name, line, want string }{
		{"arguments", "/ban 3 1d being rude", "CMD#me#ban#3#1d#being#rude#%"},
		{"spaces survive for a password", "/my  pass ", "CMD#me#my##pass##%"},
		{"escaping", "/g 100% #1", "CMD#me#g#100<percent>#<num>1#%"},
		{"chat", "hello /there", "CT#me#hello /there#%"},
		{"a lone slash", "/", "CT#me#/#%"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent []string
			s := commandSession(&sent, protocol.FeatureCommandPackets)
			if !slices.Equal(sent, []string{"CML#%"}) {
				t.Fatalf("after joining the session sent %q, want the request for the command list", sent)
			}
			sent = nil
			s.SendOOC("me", tc.line)
			if !slices.Equal(sent, []string{tc.want}) {
				t.Errorf("sent %q, want %q", sent, tc.want)
			}
		})
	}
	var sent []string
	s := commandSession(&sent)
	s.SendOOC("me", "/ban 3")
	if !slices.Equal(sent, []string{"CT#me#/ban 3#%"}) {
		t.Errorf("a server without command packets got %q", sent)
	}
}

func hintTexts(hints []CommandHint) []string {
	out := make([]string, len(hints))
	for i, h := range hints {
		out[i] = h.Text
	}
	return out
}

func TestCommandHints(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureCommandPackets)
	evs := s.HandlePacket(protocol.NewPacket("CML",
		`{"name":"mute","aliases":["silence"],"description":"Mutes a person.","forms":[{"usage":"/mute <person> [loud]","arguments":[{"name":"person","type":"person"},{"name":"loud","type":"yes_no","default":"no"}]}]}`,
		`{"name":"area_lock","description":"Locks.","forms":[{"usage":"/area_lock <mode>","arguments":[{"name":"mode","type":"choice","choices":["open","closed"]}]}]}`,
		`not json`,
		`{"name":"pm","forms":[{"usage":"/pm <text>","arguments":[{"name":"text","type":"text","rest":true}]}]}`,
	))
	if len(evs) != 1 || evs[0].Kind != EventCommandsUpdated || len(s.Commands) != 3 {
		t.Fatalf("events %+v, %d commands", evs, len(s.Commands))
	}
	s.HandlePacket(protocol.NewPacket("PR", "4", "0"))
	s.HandlePacket(protocol.NewPacket("PU", "4", "1", "Phoenix"))

	for _, tc := range []struct {
		line  string
		texts []string
		take  string // the line after taking the first row
	}{
		{"/", []string{"/area_lock", "/mute", "/pm"}, "/area_lock "},
		{"/si", []string{"/silence"}, "/silence "},
		{"/MU", []string{"/mute"}, "/mute "},
		{"/area_lock ", []string{"open", "closed", "/area_lock <mode>"}, "/area_lock open "},
		{"/area_lock cl", []string{"closed", "/area_lock <mode>"}, "/area_lock closed "},
		{"/silence ", []string{"4", "/mute <person> [loud]"}, "/silence 4 "},
		{"/mute 4 n", []string{"no", "/mute <person> [loud]"}, "/mute 4 no "},
		{"/pm some long text", []string{"/pm <text>"}, ""},
		{"/unknown x", nil, ""},
		{"hello", nil, ""},
	} {
		hints := s.CommandHints(tc.line)
		if !slices.Equal(hintTexts(hints), tc.texts) {
			t.Errorf("%q offers %q, want %q", tc.line, hintTexts(hints), tc.texts)
			continue
		}
		if len(hints) > 0 && hints[0].Line != tc.take {
			t.Errorf("%q: taking the first row gives %q, want %q", tc.line, hints[0].Line, tc.take)
		}
	}

	// A new list replaces the old one, as after a logout.
	s.HandlePacket(protocol.NewPacket("CML", `{"name":"pm","forms":[]}`))
	if got := hintTexts(s.CommandHints("/")); !slices.Equal(got, []string{"/pm"}) {
		t.Errorf("after the new list: %q", got)
	}
}

func TestHintsForSeveralValues(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureCommandPackets)
	s.Chars = []CharacterSlot{{Name: "Phoenix Wright"}, {Name: "Apollo"}}
	s.HandlePacket(protocol.NewPacket("CML",
		`{"name":"kick","forms":[{"usage":"k","arguments":[{"name":"uids","type":"person","separator":","},{"name":"reason","type":"text","rest":true}]}]}`,
		`{"name":"pair","forms":[{"usage":"p","arguments":[{"name":"uids","type":"person","rest":true,"separator":" "}]}]}`,
		`{"name":"curse","forms":[{"usage":"c","arguments":[{"name":"characters","type":"text","rest":true,"separator":",","list":"character"}]}]}`,
	))
	for _, id := range []string{"4", "7", "40"} {
		s.HandlePacket(protocol.NewPacket("PR", id, "0"))
	}
	for _, tc := range []struct {
		line string
		want []string // the lines after taking each row
	}{
		{"/kick ", []string{"/kick 4", "/kick 7", "/kick 40"}},
		{"/kick 4", []string{"/kick 4,", "/kick 40"}},
		{"/kick 4,", []string{"/kick 4,7", "/kick 4,40"}},
		{"/kick 4,7", []string{"/kick 4,7,"}},
		{"/kick 4,7 ", nil},
		{"/pair 4 ", []string{"/pair 4 7 ", "/pair 4 40 "}},
		{"/curse Apollo, pho", []string{"/curse Apollo, Phoenix Wright"}},
	} {
		var got []string
		for _, hint := range s.CommandHints(tc.line) {
			if hint.Line != "" {
				got = append(got, hint.Line)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%q offers %q, want %q", tc.line, got, tc.want)
		}
	}
}

func TestPlayersOfOurAreaComeFirst(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureCommandPackets)
	s.HandlePacket(protocol.NewPacket("CML", `{"name":"pm","forms":[{"usage":"p","arguments":[{"name":"uid","type":"person"}]}]}`))
	s.PlayerID = 5
	for id, area := range []string{"0", "2", "0", "2", "1", "2"} {
		s.HandlePacket(protocol.NewPacket("PR", strconv.Itoa(id), "0"))
		s.HandlePacket(protocol.NewPacket("PU", strconv.Itoa(id), "3", area))
	}
	if got, want := hintTexts(s.CommandHints("/pm ")), []string{"1", "3", "5", "0", "2", "4", "p"}; !slices.Equal(got, want) {
		t.Errorf("offers %q, want %q", got, want)
	}
}

func TestHintsForListsWeHaveOurselves(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureCommandPackets, protocol.FeatureSettingsList)
	s.Chars = []CharacterSlot{{Name: "Phoenix Wright"}, {Name: "Apollo"}}
	s.Music = []string{"== Trials ==", "Cross Examination.opus", "Objection.mp3"}
	s.HandlePacket(protocol.NewPacket("CML",
		`{"name":"switch","forms":[{"arguments":[{"name":"c","type":"text","rest":true,"list":"character"}]}]}`,
		`{"name":"play","forms":[{"arguments":[{"name":"s","type":"text","rest":true,"list":"song"}]}]}`,
		`{"name":"area","forms":[{"arguments":[{"name":"id","type":"number","list":"area","choices":["0","1"],"meanings":["Lobby","Courtroom"]}]}]}`,
		`{"name":"config","forms":[{"arguments":[{"name":"page","list":"setting_page"}]},{"arguments":[{"name":"page","list":"setting_page"},{"name":"setting","list":"setting"},{"name":"value","rest":true,"list":"setting_value"}]}]}`,
	))
	offered := func(line string) []string {
		var texts []string
		for _, hint := range s.CommandHints(line) {
			if hint.Line != "" {
				texts = append(texts, hint.Line)
			}
		}
		return texts
	}
	check := func(line string, want ...string) {
		t.Helper()
		if got := offered(line); !slices.Equal(got, want) {
			t.Errorf("%q offers %q, want %q", line, got, want)
		}
	}
	check("/switch Phoenix W", "/switch Phoenix Wright ")
	check("/play exam", "/play Cross Examination.opus ")
	check("/play ", "/play Cross Examination.opus ", "/play Objection.mp3 ")
	check("/area court", "/area 1 ")

	check("/config ")
	s.HandlePacket(protocol.NewPacket("STL", "", `{"page":"area","title":"This area"}`, `{"page":"server","title":"Server"}`))
	check("/config ", "/config server ")
	check("/config nonsense ")
	check("/config server ")
	s.HandlePacket(protocol.NewPacket("STL", "server", `{"name":"Options/logging","type":"choice","value":"full","choices":["full","modcall"],"command":["x"]}`, `{"name":"Options/motd","type":"text"}`))
	check("/config server log", "/config server Options/logging ")
	check("/config server Options/logging m", "/config server Options/logging modcall ")
	if want := []string{"CML#%", "STL#%", "STL#server#%"}; !slices.Equal(sent, want) {
		t.Errorf("sent %q, want %q", sent, want)
	}
}

func TestHintsLeaveOutFormsThatNoLongerFit(t *testing.T) {
	var sent []string
	s := commandSession(&sent, protocol.FeatureCommandPackets)
	s.HandlePacket(protocol.NewPacket("CML",
		`{"name":"config","forms":[{"usage":"/config"},{"usage":"/config <page>","arguments":[{"name":"page"}]},{"usage":"/config <page> <setting>","arguments":[{"name":"page"},{"name":"setting"}]}]}`,
		`{"name":"set","forms":[{"usage":"/set on <a>","arguments":[{"name":"m","type":"choice","choices":["on"]},{"name":"a"}]},{"usage":"/set off <b>","arguments":[{"name":"m","type":"choice","choices":["off"]},{"name":"b"}]}]}`,
		`{"name":"old","forms":[{"usage":"/old <x>"},{"usage":"/old"}]}`,
	))
	for _, tc := range []struct {
		line string
		want []string
	}{
		{"/config ", []string{"/config <page>", "/config <page> <setting>"}},
		{"/config server ", []string{"/config <page> <setting>"}},
		{"/config server x y", []string{"/config", "/config <page>", "/config <page> <setting>"}},
		{"/set o", []string{"on", "off", "/set on <a>", "/set off <b>"}},
		{"/set OFF ", []string{"/set off <b>"}},
		{"/old 1", []string{"/old <x>"}},
	} {
		if got := hintTexts(s.CommandHints(tc.line)); !slices.Equal(got, tc.want) {
			t.Errorf("%q shows %q, want %q", tc.line, got, tc.want)
		}
	}
}

func TestFormLine(t *testing.T) {
	form := CommandForm{Arguments: []CommandArgument{{Name: "person"}, {Name: "until", Optional: true}, {Name: "reason", Optional: true, Rest: true}}}
	for _, tc := range []struct {
		typed         []string
		line, missing string
	}{
		{nil, "", "person"},
		{[]string{"4"}, "/mute 4", ""},
		{[]string{"4", " 1d ", "too loud"}, "/mute 4 1d too loud", ""},
		{[]string{"4", "", "too loud"}, "", "until"},
	} {
		if line, missing := form.Line("mute", tc.typed); line != tc.line || missing != tc.missing {
			t.Errorf("%q gives %q, missing %q, want %q, %q", tc.typed, line, missing, tc.line, tc.missing)
		}
	}
}

func TestAnAddedPlayerStartsWhereTheHandshakeEnds(t *testing.T) {
	var sent, sentAdded []string
	s := commandSession(&sent, protocol.FeatureCommandPackets)
	s.Chars = []CharacterSlot{{Name: "Phoenix"}, {Name: "Edgeworth"}}
	s.HandlePacket(protocol.NewPacket("PR", "4", "0"))
	added := s.ForAddedPlayer(func(p protocol.Packet) error {
		sentAdded = append(sentAdded, p.String())
		return nil
	}, 9)
	if added.Phase() != PhaseLoading || added.PlayerID != 9 || len(added.Players()) != 1 {
		t.Fatalf("phase %v, id %d, %d players", added.Phase(), added.PlayerID, len(added.Players()))
	}
	added.HandlePacket(protocol.NewPacket("CharsCheck", "-1", "0"))
	added.HandlePacket(protocol.NewPacket("PR", "5", "0"))
	if !added.Chars[0].Taken || s.Chars[0].Taken || len(s.Players()) != 1 {
		t.Error("the two sessions must not share their state")
	}
	added.HandlePacket(protocol.NewPacket("DONE"))
	added.PickCharacter(1)
	if added.Phase() != PhaseReady || !slices.Equal(sentAdded, []string{"CML#%", "CC#9#1#hdid#%"}) {
		t.Errorf("phase %v, sent %q", added.Phase(), sentAdded)
	}
}

func TestCommandGroupsKeepTheirOrder(t *testing.T) {
	commands, groups := parseCommands([]string{
		`{"name":"roll","group":"Dice","icon":"dice","section":"Courtroom"}`, `{"name":"ban","group":"Bans"}`, `{"name":"coin","group":"Dice"}`, `{"name":"x"}`})
	want := []CommandGroup{{"Dice", "dice", "Courtroom"}, {Title: "Bans"}, {}}
	if !slices.Equal(groups, want) {
		t.Errorf("groups %v, want %v", groups, want)
	}
	if commands[0].Name != "ban" || commands[0].Title != "Bans" {
		t.Errorf("first command %+v", commands[0])
	}
}

func TestReadLine(t *testing.T) {
	one := CommandForm{Usage: "/area <id>", Arguments: []CommandArgument{{Name: "id"}}}
	two := CommandForm{Usage: "/area <id> <who>", Arguments: []CommandArgument{{Name: "id"}, {Name: "who", Rest: true}}}
	s := &Session{Commands: []Command{{Name: "area", Aliases: []string{"goto"}, Forms: []CommandForm{one, two}}}}
	command, form, typed := s.ReadLine("/Goto ? Miles Edgeworth")
	if command == nil || form != 1 || !slices.Equal(typed, []string{"?", "Miles Edgeworth"}) {
		t.Errorf("form %d, typed %q", form, typed)
	}
	if command, _, _ := s.ReadLine("/nope 1"); command != nil {
		t.Errorf("found %q", command.Name)
	}
}
