package courtroom

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	benchLifecycleText   = "Take that! This is an ordinary line of chat with enough text to pace."
	benchTypewriterChars = 256
	benchFullINEmotes    = 60
	benchFullINIFrames   = 4
)

func BenchmarkMessageArrivalToTypewriter(b *testing.B) {
	room, sess, _, _ := newCourtroomRig(b)
	sess.Features = protocol.ParseFeatures([]string{
		protocol.FeatureCCCCIC, protocol.FeatureLoopingSFX, protocol.FeatureAdditive,
		protocol.FeatureEffects, protocol.FeatureYOffset, protocol.FeatureCustomBlips,
	})
	msg := benchMessage(benchLifecycleText)
	wire := protocol.BuildServerMS(msg).String()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		room.SkipToIdle()
		packet, err := protocol.ParsePacket(wire)
		if err != nil {
			b.Fatal(err)
		}
		for _, event := range sess.HandlePacket(packet) {
			room.HandleEvent(event)
		}
		room.Update(0)
	}
}

func BenchmarkTypewriterStart(b *testing.B) {
	text := strings.Repeat("plain text with \\c1colour\\c0 and \\b bold\\b ", benchTypewriterChars/16)
	tw := NewTypewriter()
	b.ReportAllocs()
	for range b.N {
		tw.Start(text)
	}
}

func BenchmarkTypewriterPacing(b *testing.B) {
	text := strings.Repeat("character pacing text ", benchTypewriterChars/8)
	tw := NewTypewriter()
	tw.Start(text)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if tw.Done() {
			b.StopTimer()
			tw.Start(text)
			b.StartTimer()
		}
		tw.Update(DefaultCharInterval)
	}
}

func BenchmarkParseCharINIFull(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("[Options]\nshowname=Phoenix\nside=def\nblips=male\n[Emotions]\nnumber=")
	sb.WriteString(fmt.Sprint(benchFullINEmotes))
	sb.WriteByte('\n')
	for i := 1; i <= benchFullINEmotes; i++ {
		fmt.Fprintf(&sb, "%d=emote%d#-#normal%d#0#0\n", i, i, i)
	}
	sb.WriteString("[SoundN]\n")
	for i := 1; i <= benchFullINEmotes; i++ {
		fmt.Fprintf(&sb, "%d=sound%d\n", i, i)
	}
	sb.WriteString("[SoundT]\n")
	for i := 1; i <= benchFullINEmotes; i++ {
		fmt.Fprintf(&sb, "%d=%d\n", i, i)
	}
	sb.WriteString("[SoundL]\n")
	for i := 1; i <= benchFullINEmotes; i++ {
		fmt.Fprintf(&sb, "%d=1\n", i)
	}
	sb.WriteString("[Blips]\n")
	for i := 1; i <= benchFullINEmotes; i++ {
		fmt.Fprintf(&sb, "%d=male\n", i)
	}
	sb.WriteString("[-_FrameScreenshake]\n")
	for frame := 0; frame < benchFullINIFrames; frame++ {
		fmt.Fprintf(&sb, "%d=shake%d\n", frame, frame)
	}
	for i := 1; i <= benchFullINEmotes; i++ {
		for _, prefix := range [...]string{"(b)", "(a)"} {
			for frame := 0; frame < benchFullINIFrames; frame++ {
				fmt.Fprintf(&sb, "[%snormal%d_FrameScreenshake]\n%d=shake%d\n", prefix, i, frame, frame)
			}
		}
	}
	sb.WriteString("[Shouts]\ncustom_name=Custom\nobjection_name=Objection!\n")
	data := []byte(sb.String())
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := ParseCharINI(data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTypewriterStripMarkup(b *testing.B) {
	text := strings.Repeat("plain \\c1coloured\\c0 \\b bold\\b text ", benchTypewriterChars/8)
	b.ReportAllocs()
	for range b.N {
		_ = StripChatMarkup(text)
	}
}

func BenchmarkStripChatMarkupClean(b *testing.B) {
	text := strings.Repeat("ordinary chat text without markers ", benchTypewriterChars/8)
	b.ReportAllocs()
	for range b.N {
		_ = StripChatMarkup(text)
	}
}

func BenchmarkMessageBeginImmediate(b *testing.B) {
	room, _, _, _ := newCourtroomRig(b)
	msg := benchMessage(benchLifecycleText)
	msg.Immediate = true
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		room.HandleEvent(Event{Kind: EventMessage, Message: msg})
		room.Update(0)
		room.SkipToIdle()
	}
}
