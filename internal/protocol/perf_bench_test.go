package protocol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	aolib "github.com/AO-Underground/aolib/go/v2"
	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
)

const (
	benchListChars    = 500
	benchListSongs    = 300
	benchEvidence     = 50
	benchAreaUpdates  = 12
	benchReadQueueCap = 8
)

type benchTypedPacket struct {
	name   string
	wire   []byte
	packet aolib.Outgoing
}

func benchTypedPackets(b *testing.B) []benchTypedPacket {
	b.Helper()
	ms := &aolib.MSToClient{
		DeskModifier: aolib.DeskModifierShown, Preanim: "-", Character: "Phoenix", Emote: "thinking",
		Message: "Hold it! #1 & 100% $cash", Side: aolib.SideDef, SfxName: "1",
		EmoteModifier: aolib.EmoteModifierObjectionZoom, CharID: 2, SfxDelay: 3,
		ShoutModifier: aolib.ShoutModifierObjection, EvidenceID: 4, Flip: aolib.FlipHorizontal,
		Realization: true, TextColor: aolib.TextColorOrange, Showname: "Nick",
		PairedCharID: 4, PairedOrder: 1, PairedName: "Edgeworth", PairedEmote: "pointing",
		Offset: aolib.Offset{X: 5, Y: -10}, PairedOffset: aolib.Offset{X: 12, Y: 8},
		PairedFlip: aolib.FlipHorizontal, NoninterruptingPreanim: true, SfxLooping: true,
		Screenshake: true, FramesShake: "pre^(b)thinking^(a)thinking^",
		FramesRealization: "pre^(b)thinking^(a)thinking^", FramesSfx: "pre^(b)thinking^(a)thinking^",
		Additive: true, Effect: aolib.Effect{Name: "realization", Folder: "default", Sound: "sfx-realization"},
	}
	sc := &aolib.SC{CharData: make([]aolib.SCCharDataItem, benchListChars)}
	for i := range sc.CharData {
		sc.CharData[i] = aolib.SCCharDataItem{Name: "character" + strconv.Itoa(i), Desc: "A character description", Evidence: "evidence"}
	}
	sm := &aolib.SM{MusicList: make([]aolib.SMMusicListItem, benchListSongs)}
	for i := range sm.MusicList {
		sm.MusicList[i] = aolib.SMMusicListItem{Name: "music/track" + strconv.Itoa(i) + ".ogg"}
	}
	le := &aolib.LE{Evidence: make([]aolib.LEEvidenceItem, benchEvidence)}
	for i := range le.Evidence {
		le.Evidence[i] = aolib.LEEvidenceItem{Name: "Evidence " + strconv.Itoa(i), Description: "A description with # and & and %", Image: "evidence/image" + strconv.Itoa(i) + ".png"}
	}
	arup := &aolib.ARUP{UpdateType: aolib.AreaUpdateTypePlayerCount, UpdateData: make([]string, benchAreaUpdates)}
	for i := range arup.UpdateData {
		arup.UpdateData[i] = strconv.Itoa(i)
	}
	values := []struct {
		name string
		p    aolib.Outgoing
	}{
		{"MS28AllFields", ms},
		{"CT", &aolib.CTToClient{Name: "Phoenix", Message: "OOC #1 & 100% $cash", IsFromServer: true}},
		{"MC", &aolib.MCToClient{Name: "music/track.ogg", CharID: 2, Showname: "Nick", Looping: true, Channel: aolib.MusicChannelMusic}},
		{"BN", &aolib.BN{Background: "court", Position: "def"}},
		{"HP", &aolib.HPToClient{Bar: aolib.PenaltyBarDefense, Value: 7}},
		{"ARUP", arup},
		{"SM300Songs", sm},
		{"SC500Chars", sc},
		{"LE50Evidence", le},
	}
	out := make([]benchTypedPacket, len(values))
	for i, value := range values {
		wire, err := aolib.Encode(value.p, aolib.WireFanta)
		if err != nil {
			b.Fatalf("encode %s fixture: %v", value.name, err)
		}
		decoded, err := aolib.DecodeToClient(wire, aolib.WireFanta)
		if err != nil {
			b.Fatalf("decode %s fixture: %v", value.name, err)
		}
		packet, ok := decoded.(aolib.Outgoing)
		if !ok {
			b.Fatalf("decode %s fixture returned %T", value.name, decoded)
		}
		out[i] = benchTypedPacket{name: value.name, wire: wire, packet: packet}
	}
	return out
}

func BenchmarkPacketDecode(b *testing.B) {
	for _, tc := range benchTypedPackets(b) {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, err := aolib.DecodeToClient(tc.wire, aolib.WireFanta); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPacketEncode(b *testing.B) {
	for _, tc := range benchTypedPackets(b) {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, err := aolib.Encode(tc.packet, aolib.WireFanta); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPositionalDecode(b *testing.B) {
	typed := benchTypedPackets(b)
	cases := []struct {
		name string
		wire string
	}{
		{"MS26", NewPacket("MS", fixture26Paired...).String()},
		{"MS28AllFields", NewPacket("MS", fixture28Paired...).String()},
	}
	for _, tc := range typed {
		cases = append(cases, struct {
			name string
			wire string
		}{tc.name, string(tc.wire)})
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, err := ParsePacket(tc.wire); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkMSParse(b *testing.B) {
	for _, tc := range []struct {
		name     string
		fields   []string
		features FeatureSet
	}{
		{"MS26", fixture26Paired, ParseFeatures([]string{FeatureCCCCIC})},
		{"MS28AllFields", fixture28Paired, allFeatures()},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, err := ParseMS(tc.fields, tc.features, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkMSEncode(b *testing.B) {
	for _, tc := range []struct {
		name     string
		features FeatureSet
	}{
		{"MS26", ParseFeatures([]string{FeatureCCCCIC})},
		{"MS28AllFields", allFeatures()},
	} {
		b.Run(tc.name, func(b *testing.B) {
			msg := baseOutgoing()
			b.ReportAllocs()
			for range b.N {
				_ = msg.Fields(tc.features)
			}
		})
	}
}

func BenchmarkFantaCode(b *testing.B) {
	const raw = "clean text with # % & $ and <num> <percent> <dollar> <and>"
	escaped := EncodeField(raw)
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"Clean", "ordinary chat text"},
		{"Escaped", raw},
	} {
		b.Run("Encode"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_ = EncodeField(tc.value)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"Clean", "ordinary chat text"},
		{"Escaped", escaped},
	} {
		b.Run("Decode"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_ = DecodeField(tc.value)
			}
		})
	}
}

func BenchmarkNewTypedPacket(b *testing.B) {
	packet := &aolib.CTToServer{Name: "Phoenix", Message: "OOC #1 & 100% $cash"}
	b.ReportAllocs()
	for range b.N {
		_ = NewTypedPacket(packet)
	}
}

// BenchmarkConnRead times one complete WebSocket read, decode, queue and delivery.
// The server sends the next frame only after the previous one was delivered, so the bounded queues never hide work.
func BenchmarkConnRead(b *testing.B) {
	wire := []byte(NewPacket("CT", "Phoenix", "OOC #1 & 100% $cash", "0").String())
	requests := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		for range requests {
			if err := ws.Write(r.Context(), websocket.MessageText, wire); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	conn, err := Dial(context.Background(), netproxy.Direct(), wsURL(srv), DialOptions{ReadBacklogCap: benchReadQueueCap})
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()
	defer close(requests)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		requests <- struct{}{}
		packet, ok := <-conn.Incoming()
		if !ok {
			b.Fatal("connection closed during read benchmark")
		}
		if packet.Header != "CT" {
			b.Fatalf("header = %q", packet.Header)
		}
	}
}

func BenchmarkPacketString(b *testing.B) {
	packet := NewPacket("MS", fixture28Paired...)
	b.ReportAllocs()
	for range b.N {
		_ = packet.String()
	}
}

func BenchmarkParsePacketClean(b *testing.B) {
	wire := NewPacket("CT", "Phoenix", strings.Repeat("ordinary chat text ", 8), "0").String()
	b.ReportAllocs()
	for range b.N {
		if _, err := ParsePacket(wire); err != nil {
			b.Fatal(err)
		}
	}
}
