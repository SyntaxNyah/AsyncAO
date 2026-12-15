package ui

import "github.com/SyntaxNyah/AsyncAO/internal/tab"

// oocTexts returns the text of each OOC line in l, for tests that assert on the joined log.
func oocTexts(l *tab.Logs) []string {
	ooc := l.OOC()
	out := make([]string, len(ooc))
	for i := range ooc {
		out[i] = ooc[i].Text
	}
	return out
}

// icTexts returns the text of each IC line in l.
func icTexts(l *tab.Logs) []string {
	ic := l.IC()
	out := make([]string, len(ic))
	for i := range ic {
		out[i] = ic[i].Text
	}
	return out
}
