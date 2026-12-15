package sound

import "testing"

// Compile-time guard that the no-op sound implements the interface.
var _ Sound = NopSound{}

// TestNopSoundStop pins that the silent sink is safe to stop, including from its zero value.
func TestNopSoundStop(t *testing.T) {
	var s NopSound
	s.Stop()
	(&s).Stop()
}

// TestParseAOLoopSidecarNoData pins the empty and key-less cases: no sidecar, or one with no key/value line, returns
// ok=false; a key/value line with no known keys returns ok=true with the neutral zero window.
func TestParseAOLoopSidecarNoData(t *testing.T) {
	if _, ok := ParseAOLoopSidecar(nil, 44100); ok {
		t.Error("empty sidecar returned ok=true")
	}
	if _, ok := ParseAOLoopSidecar([]byte("comments only\nnot a key value line\n"), 44100); ok {
		t.Error("sidecar with no key=value line returned ok=true")
	}
	pts, ok := ParseAOLoopSidecar([]byte("unknown_key=7\n"), 44100)
	if !ok {
		t.Fatal("sidecar with an unknown key=value line returned ok=false")
	}
	if pts.StartSec != 0 || pts.EndSec != 0 || pts.HaveEnd {
		t.Errorf("unknown-only sidecar = %+v, want neutral window", pts)
	}
}

// TestParseAOLoopSidecarAdditiveSeconds pins our additive *_sec keys: case-insensitive, order-independent, and
// length resolves against the final start bound.
func TestParseAOLoopSidecarAdditiveSeconds(t *testing.T) {
	data := []byte("Loop_Length_SEC=2.5\nLOOP_START_SEC=1.5\n")
	pts, ok := ParseAOLoopSidecar(data, 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 1.5 {
		t.Errorf("StartSec = %v, want 1.5", pts.StartSec)
	}
	if !pts.HaveEnd || pts.EndSec != 4.0 {
		t.Errorf("EndSec = %v (HaveEnd=%v), want 4.0 (start 1.5 + length 2.5)", pts.EndSec, pts.HaveEnd)
	}

	// An unparsable *_sec value is absent, letting the legacy grammar stand.
	pts, ok = ParseAOLoopSidecar([]byte("loop_start=44100\nloop_start_sec=bogus\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 1 {
		t.Errorf("StartSec = %v, want the legacy 1 second when *_sec is unparsable", pts.StartSec)
	}
}

// TestParseAOLoopSidecarEndBeatsLength pins the bound precedence: an explicit end wins over a length, whichever
// order the lines appear in, and the length is only applied when no end exists.
func TestParseAOLoopSidecarEndBeatsLength(t *testing.T) {
	pts, ok := ParseAOLoopSidecar([]byte("loop_start_sec=1\nloop_length_sec=5\nloop_end_sec=10\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if !pts.HaveEnd || pts.EndSec != 10 {
		t.Errorf("EndSec = %v (HaveEnd=%v), want explicit end 10", pts.EndSec, pts.HaveEnd)
	}
	pts, ok = ParseAOLoopSidecar([]byte("loop_start_sec=1\nloop_length_sec=5\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if !pts.HaveEnd || pts.EndSec != 6 {
		t.Errorf("EndSec = %v (HaveEnd=%v), want start+length 6", pts.EndSec, pts.HaveEnd)
	}
}

// TestParseAOLoopSidecarLegacyUnitsAndCase pins the legacy grammar quirks: bare legacy keys are case-sensitive,
// suffixed values are already seconds, and seconds=true only enables on the exact lowercase spelling and only for
// later lines.
func TestParseAOLoopSidecarLegacyUnitsAndCase(t *testing.T) {
	pts, ok := ParseAOLoopSidecar([]byte("LOOP_START=999\nloop_start=10s\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 10 {
		t.Errorf("StartSec = %v, want 10 (lowercase legacy key with an s suffix)", pts.StartSec)
	}

	// The suffixed value is seconds even before seconds=true.
	pts, ok = ParseAOLoopSidecar([]byte("loop_start=2.5s\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 2.5 {
		t.Errorf("StartSec = %v, want 2.5 seconds from the suffix", pts.StartSec)
	}

	// The exact spelling is required: "True" does not switch a later value into seconds mode.
	pts, ok = ParseAOLoopSidecar([]byte("seconds=True\nloop_start=2.5\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 0 {
		t.Errorf("StartSec = %v, want 0 (2.5 is not an unsigned sample count, and True is not seconds=true)", pts.StartSec)
	}
}

// TestParseDROLoopSidecar pins the DRO manifest lookup: section and key names fold case, the filename is matched
// case-insensitively, the first matching section wins, quoted values unquote, play_once accepts true/1, and
// seconds=true converts the loop values as floats.
func TestParseDROLoopSidecar(t *testing.T) {
	data := []byte(`
orphan=ignored
[0]
FILENAME="Folder/Track.opus"
Play_Once=1
LOOP_START=44100
loop_end=88200

[1]
filename="folder/track.opus"
play_once=true
loop_start=1
loop_end=2
`)
	meta, ok := ParseDROLoopSidecar(data, "folder/track.opus", 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if !meta.PlayOnce {
		t.Error("PlayOnce = false, want true from play_once=1")
	}
	if meta.Loop.StartSec != 1 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 2 {
		t.Errorf("Loop = %+v, want [1, 2) from the first matching section at 44100Hz", meta.Loop)
	}

	seconds := []byte("[0]\nfilename=Song.opus\nseconds=true\nplay_once=true\nloop_start=1.5\nloop_end=3.5\n")
	meta, ok = ParseDROLoopSidecar(seconds, "Song.opus", 0)
	if !ok {
		t.Fatal("seconds manifest not found")
	}
	if !meta.PlayOnce || meta.Loop.StartSec != 1.5 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 3.5 {
		t.Errorf("seconds manifest = %+v, want play_once with [1.5, 3.5)", meta)
	}

	if _, ok := ParseDROLoopSidecar(data, "missing.opus", 44100); ok {
		t.Error("a manifest without the track returned ok=true")
	}
}

// TestParseDROLoopSidecarBadSampleDegrades pins the DRO sample parse: a non-numeric sample value is 0 seconds rather
// than an error, while a present loop_end still marks HaveEnd.
func TestParseDROLoopSidecarBadSampleDegrades(t *testing.T) {
	data := []byte("[0]\nfilename=Track.opus\nloop_start=oops\nloop_end=oops\n")
	meta, ok := ParseDROLoopSidecar(data, "Track.opus", 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if meta.Loop.StartSec != 0 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 0 {
		t.Errorf("Loop = %+v, want 0 start and end with HaveEnd true", meta.Loop)
	}
	// With no sample rate and no seconds mode, sample values have no conversion.
	meta, ok = ParseDROLoopSidecar(data, "Track.opus", 0)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if meta.Loop.StartSec != 0 || meta.Loop.HaveEnd {
		t.Errorf("zero sample-rate Loop = %+v, want zero start and no end", meta.Loop)
	}
}

// TestMusicURLHelpers pins sidecar detection, relative-path unescaping and the folder manifest URL: all refuse a
// raw query or fragment (a direct link), unescape per segment, and keep the manifest folder spelling as emitted.
func TestMusicURLHelpers(t *testing.T) {
	const origin = "https://assets.example/"
	encoded := origin + "sounds/music/Folder%20A/My%20Track.opus"
	if !HasLoopSidecars(encoded) {
		t.Errorf("HasLoopSidecars(%q) = false, want true", encoded)
	}
	for _, direct := range []string{
		origin + "sounds/music/Folder/Track.opus?token=1",
		origin + "sounds/music/Folder/Track.opus#frag",
		origin + "other/Folder/Track.opus",
	} {
		if HasLoopSidecars(direct) {
			t.Errorf("HasLoopSidecars(%q) = true, want false", direct)
		}
		if _, ok := MusicRelPath(direct); ok {
			t.Errorf("MusicRelPath(%q) succeeded, want false", direct)
		}
		if _, ok := DROLoopManifestURL(direct); ok {
			t.Errorf("DROLoopManifestURL(%q) succeeded, want false", direct)
		}
	}

	rel, ok := MusicRelPath(encoded)
	if !ok {
		t.Fatalf("MusicRelPath(%q) = false", encoded)
	}
	if rel != "Folder A/My Track.opus" {
		t.Errorf("MusicRelPath = %q, want %q", rel, "Folder A/My Track.opus")
	}

	manifest, ok := DROLoopManifestURL(encoded)
	if !ok {
		t.Fatalf("DROLoopManifestURL(%q) = false", encoded)
	}
	wantManifest := origin + "sounds/music/Folder%20A/Folder%20A.ini"
	if manifest != wantManifest {
		t.Errorf("DROLoopManifestURL = %q, want %q", manifest, wantManifest)
	}

	if _, ok := DROLoopManifestURL(origin + "sounds/music/Track.opus"); ok {
		t.Error("a track directly in sounds/music has no folder manifest; got ok=true")
	}
}

// TestParseAOLoopSidecarLineTokenizing pins the raw line handling: CRLF endings lose their \r, bare comment lines
// need no special syntax, surrounding spaces trim, only the first value after '=' counts, and an empty value is a
// failed numeric parse (0 samples, not a reason to reject the file).
func TestParseAOLoopSidecarLineTokenizing(t *testing.T) {
	data := []byte("\r\n; a bare comment with no equals sign\r\n loop_start = 1=2 \r\n\r\nloop_end=3\r\n")
	pts, ok := ParseAOLoopSidecar(data, 1)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 1 {
		t.Errorf("StartSec = %v, want 1 (only the first value after '=' counts)", pts.StartSec)
	}
	if !pts.HaveEnd || pts.EndSec != 3 {
		t.Errorf("EndSec = %v (HaveEnd=%v), want 3", pts.EndSec, pts.HaveEnd)
	}

	pts, ok = ParseAOLoopSidecar([]byte("loop_start=\nloop_end=\n"), 1)
	if !ok {
		t.Fatal("ok = false, want true for a file whose keys are present but empty")
	}
	if pts.StartSec != 0 {
		t.Errorf("empty loop_start StartSec = %v, want 0", pts.StartSec)
	}
	// AO2's toUInt() degrades a present but empty loop_end to 0, which still counts as defining the end.
	if !pts.HaveEnd || pts.EndSec != 0 {
		t.Errorf("empty loop_end = EndSec %v HaveEnd %v, want 0 / true", pts.EndSec, pts.HaveEnd)
	}
}

// TestParseAOLoopSidecarGarbageAndExtremeValues pins AO2's no-validation discipline: non-numeric, negative and
// overflowing values never panic and degrade silently; negative seconds mode is allowed as Qt's toDouble permits;
// large valid sample counts survive the conversion.
func TestParseAOLoopSidecarGarbageAndExtremeValues(t *testing.T) {
	cases := []struct {
		name string
		data string
		rate int
		want float64
	}{
		{"non-numeric sample", "loop_start=notanumber\n", 44100, 0},
		{"negative sample fails toUInt", "loop_start=-100\n", 44100, 0},
		{"negative seconds is allowed", "seconds=true\nloop_start=-1.5\n", 44100, -1.5},
		{"64-bit overflow degrades to zero", "loop_start=99999999999999999999\n", 1, 0},
		{"large valid 64-bit sample count", "loop_start=1000000000000\n", 1, 1000000000000},
		{"unparsable end still parses start", "loop_start=10\nloop_end=nope\n", 1, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pts, ok := ParseAOLoopSidecar([]byte(tc.data), tc.rate)
			if !ok {
				t.Fatal("ok = false, want true")
			}
			if pts.StartSec != tc.want {
				t.Errorf("StartSec = %v, want %v", pts.StartSec, tc.want)
			}
		})
	}
}

// TestParseAOLoopSidecarUnresolvedSampleRate pins the sniffer-failure path: sample-mode bounds stay unset with a
// zero or negative rate rather than dividing by zero, while additive *_sec bounds need no rate at all.
func TestParseAOLoopSidecarUnresolvedSampleRate(t *testing.T) {
	for _, rate := range []int{0, -1} {
		pts, ok := ParseAOLoopSidecar([]byte("loop_start=100\nloop_end=200\n"), rate)
		if !ok {
			t.Fatalf("rate %d: ok = false, want true", rate)
		}
		if pts.StartSec != 0 || pts.HaveEnd {
			t.Errorf("rate %d: window = %+v, want unset sample-mode bounds", rate, pts)
		}
		pts, ok = ParseAOLoopSidecar([]byte("loop_start=100\nloop_start_sec=5\nloop_end_sec=9\n"), rate)
		if !ok {
			t.Fatalf("rate %d: ok = false, want true", rate)
		}
		if pts.StartSec != 5 || !pts.HaveEnd || pts.EndSec != 9 {
			t.Errorf("rate %d: window = %+v, want explicit *_sec window [5, 9)", rate, pts)
		}
	}
}

// TestParseAOLoopSidecarSinglePassOrder pins the one-pass rules AO2 implements: seconds=true affects only later
// lines, and loop_length adds to the loop_start value at its own line, not the final one.
func TestParseAOLoopSidecarSinglePassOrder(t *testing.T) {
	pts, ok := ParseAOLoopSidecar([]byte("loop_start=44100\nseconds=true\nloop_end=2.5\n"), 44100)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 1 || !pts.HaveEnd || pts.EndSec != 2.5 {
		t.Errorf("window = %+v, want start 1 (sample before seconds=true) and end 2.5 (after)", pts)
	}

	pts, ok = ParseAOLoopSidecar([]byte("loop_length=100\nloop_start=50\n"), 1)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if pts.StartSec != 50 {
		t.Errorf("StartSec = %v, want 50", pts.StartSec)
	}
	if !pts.HaveEnd || pts.EndSec != 100 {
		t.Errorf("window = %+v, want start 50 and end 100 (length resolved against start 0)", pts)
	}
}

// TestParseDROLoopSidecarNegativeCases pins malformed/partial manifests: keys before a section and broken headers
// are ignored, sections without a filename never match, play_once accepts only true/1 (case-insensitively), a
// matching section without loop keys is still a valid match, and seconds=TRUE folds case like any DRO key.
func TestParseDROLoopSidecarNegativeCases(t *testing.T) {
	malformed := []byte(`
filename=ghost.opus
[broken
filename=ghost.opus
[0]
filename=Real.opus
unknown=1
[1]
filename=Other.opus
play_once=yes
loop_start=10
loop_end=20
`)
	meta, ok := ParseDROLoopSidecar(malformed, "Real.opus", 100)
	if !ok {
		t.Fatal("the valid Real.opus section was not found")
	}
	if meta.PlayOnce || meta.Loop.StartSec != 0 || meta.Loop.HaveEnd {
		t.Errorf("partial section = %+v, want zero meta (no play_once, no loop keys)", meta)
	}
	meta, ok = ParseDROLoopSidecar(malformed, "Other.opus", 100)
	if !ok {
		t.Fatal("the valid Other.opus section was not found")
	}
	if meta.PlayOnce {
		t.Error("play_once=yes = true, want false (only true or 1 counts)")
	}
	if meta.Loop.StartSec != 0.1 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 0.2 {
		t.Errorf("Other.opus loop = %+v, want [0.1, 0.2) at 100Hz", meta.Loop)
	}
	// The broken header's filename must not have formed a section, even though it is the first filename seen.
	if _, ok = ParseDROLoopSidecar(malformed, "ghost.opus", 100); ok {
		t.Error("a filename before any valid [section] matched, want ok=false")
	}

	noName := []byte("[0]\nloop_start=100\nloop_end=200\n")
	if _, ok = ParseDROLoopSidecar(noName, "Track.opus", 100); ok {
		t.Error("a section without filename matched, want ok=false")
	}
	if _, ok = ParseDROLoopSidecar(nil, "Track.opus", 100); ok {
		t.Error("an empty manifest matched, want ok=false")
	}

	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"true", true},
		{"TRUE", true},
		{"1", true},
		{" yes ", false},
		{"0", false},
		{"", false},
	} {
		data := []byte("[0]\nfilename=Track.opus\nplay_once=" + tc.value + "\n")
		meta, ok := ParseDROLoopSidecar(data, "Track.opus", 100)
		if !ok {
			t.Fatalf("play_once=%q manifest not found", tc.value)
		}
		if meta.PlayOnce != tc.want {
			t.Errorf("play_once=%q parsed as %v, want %v", tc.value, meta.PlayOnce, tc.want)
		}
	}

	upperSeconds := []byte("[0]\nfilename=Track.opus\nSECONDS=TRUE\nloop_start=1.5\nloop_end=2.5\n")
	meta, ok = ParseDROLoopSidecar(upperSeconds, "Track.opus", 100)
	if !ok {
		t.Fatal("uppercase seconds manifest not found")
	}
	if meta.Loop.StartSec != 1.5 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 2.5 {
		t.Errorf("SECONDS=TRUE loop = %+v, want seconds-mode [1.5, 2.5)", meta.Loop)
	}

	badSeconds := []byte("[0]\nfilename=Track.opus\nseconds=true\nloop_start=oops\nloop_end=oops\n")
	meta, ok = ParseDROLoopSidecar(badSeconds, "Track.opus", 100)
	if !ok {
		t.Fatal("bad seconds manifest not found")
	}
	if meta.Loop.StartSec != 0 || !meta.Loop.HaveEnd || meta.Loop.EndSec != 0 {
		t.Errorf("bad seconds loop = %+v, want 0 start/end with HaveEnd true", meta.Loop)
	}
}

// TestMusicURLHelpersEscapedSegments pins the escaping edges shared with the URL builder: an unescapable percent
// sequence is left verbatim rather than dropped, and an encoded '?' or '#' in a filename is path data, not a raw
// query/fragment (so the sidecar lookup still applies).
func TestMusicURLHelpersEscapedSegments(t *testing.T) {
	const origin = "https://assets.example/"
	badEscape := origin + "sounds/music/Folder/%ZZ.opus"
	rel, ok := MusicRelPath(badEscape)
	if !ok || rel != "Folder/%ZZ.opus" {
		t.Errorf("MusicRelPath(%q) = (%q, %v), want (%q, true)", badEscape, rel, ok, "Folder/%ZZ.opus")
	}
	manifest, ok := DROLoopManifestURL(badEscape)
	if !ok || manifest != origin+"sounds/music/Folder/Folder.ini" {
		t.Errorf("DROLoopManifestURL(%q) = (%q, %v), want the folder manifest", badEscape, manifest, ok)
	}

	encodedQuery := origin + "sounds/music/Folder/Track%3F.opus"
	if !HasLoopSidecars(encodedQuery) {
		t.Errorf("HasLoopSidecars(%q) = false, want true (an encoded ? is part of the filename)", encodedQuery)
	}
	if rel, ok = MusicRelPath(encodedQuery); !ok || rel != "Folder/Track?.opus" {
		t.Errorf("MusicRelPath(%q) = (%q, %v), want (%q, true)", encodedQuery, rel, ok, "Folder/Track?.opus")
	}
	if manifest, ok = DROLoopManifestURL(encodedQuery); !ok || manifest != origin+"sounds/music/Folder/Folder.ini" {
		t.Errorf("DROLoopManifestURL(%q) = (%q, %v), want the folder manifest", encodedQuery, manifest, ok)
	}
}
