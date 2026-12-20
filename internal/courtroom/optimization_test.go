package courtroom

import "testing"

func TestParseCharINIRepeatedPreanimKeepsFrameSectionsSeparate(t *testing.T) {
	out, err := ParseCharINI([]byte(`[Emotions]
number = 2
1 = one#shared#one#0
2 = two#shared#two#0

[shared_FrameScreenshake]
0 = pre

[(b)one_FrameScreenshake]
1 = one

[(b)two_FrameScreenshake]
2 = two
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Emotes) != 2 {
		t.Fatalf("emotes = %d", len(out.Emotes))
	}
	if got, want := out.Emotes[0].FrameShake, "shared|0=pre^(b)one|1=one^(a)one^"; got != want {
		t.Errorf("first FrameShake = %q, want %q", got, want)
	}
	if got, want := out.Emotes[1].FrameShake, "shared|0=pre^(b)two|2=two^(a)two^"; got != want {
		t.Errorf("second FrameShake = %q, want %q", got, want)
	}
}

func TestParseCharINIIgnoresFieldsAfterDeskMod(t *testing.T) {
	const (
		wantMod  = 2
		wantDesk = 3
	)
	out, err := ParseCharINI([]byte("[Emotions]\nnumber = 1\n1 = comment#pre#anim#2#3#ignored\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Emotes) != 1 {
		t.Fatalf("emotes = %d", len(out.Emotes))
	}
	e := out.Emotes[0]
	if e.Mod != wantMod || e.DeskMod != wantDesk {
		t.Errorf("mod/desk = %d/%d, want %d/%d", e.Mod, e.DeskMod, wantMod, wantDesk)
	}
}
