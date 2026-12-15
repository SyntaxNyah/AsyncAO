package courtroom

import "testing"

// The testimony badge is session state, so a tab in the background keeps it without a room.
func TestSessionTracksTheTestimonyBadge(t *testing.T) {
	_, s, _, _ := newCourtroomRig(t)
	steps := []struct {
		packet string
		want   bool
	}{
		{"RT#testimony1#%", true},
		{"RT#custom_splash#%", true}, // a custom splash leaves the badge alone
		{"RT#testimony1#1#%", false},
		{"RT#testimony1#%", true},
		{"RT#testimony2#%", false},
		{"RT#testimony1#%", true},
		{"RT#judgeruling#0#%", false},
		{"RT#testimony1#%", true},
		{"BN#gs4#def#%", false}, // a background with a position wipes the stage and the badge
	}
	for _, step := range steps {
		feed(t, s, step.packet)
		if s.Testimony != step.want {
			t.Fatalf("after %s the badge is %v, want %v", step.packet, s.Testimony, step.want)
		}
	}
}
