package courtroom

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const commandHintLimit = 8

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
		hints := s.CommandHints(tc.line, commandHintLimit)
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
	if got := hintTexts(s.CommandHints("/", commandHintLimit)); !slices.Equal(got, []string{"/pm"}) {
		t.Errorf("after the new list: %q", got)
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
