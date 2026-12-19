package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The texts of the server list: the description of a server on one line, the search, and the time of a visit.

// serverLabelRunes is the length up to which the words around a link are only its label, like "Our Discord:".
const serverLabelRunes = 26

// serverFoundAhead is how many characters of a text stay in front of the first word the search found.
const (
	serverFoundAhead       = 80
	serverFoundAheadNarrow = 20
	serverFoundLead        = 12
)

// gluedLinks puts a space between a colon and a link behind it, as in "Discord:https://…".
var gluedLinks = strings.NewReplacer(":http://", ": http://", ":https://", ": https://")

// tidyServerText removes the extra spaces and the empty lines of a description.
func tidyServerText(text string) string {
	var lines []string
	for line := range strings.Lines(gluedLinks.Replace(text)) {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// serverSentences splits a tidied text at its lines and at the ends of its sentences.
func serverSentences(text string) []string {
	var found []string
	for line := range strings.SplitSeq(text, "\n") {
		start := 0
		for i := 0; i+1 < len(line); i++ {
			if strings.IndexByte(".!?", line[i]) >= 0 && line[i+1] == ' ' {
				found = append(found, line[start:i+1])
				start = i + 2
			}
		}
		found = append(found, line[start:])
	}
	return found
}

// shortLinks replaces the links of a sentence by their host. rest is the sentence without them.
func shortLinks(sentence string) (short, rest string) {
	words := strings.Fields(sentence)
	var others []string
	for i, word := range words {
		lo, hi := urlTokenRange(word)
		if !isURLToken(word[lo:hi]) {
			others = append(others, word)
			continue
		}
		host := strings.TrimPrefix(hostOfURL(schemeForOpen(word[lo:hi])), "www.")
		words[i] = word[:lo] + host + word[hi:]
	}
	return strings.Join(words, " "), strings.Join(others, " ")
}

// serverLine is a description on one line. Sentences that only hold a link and its label are left out.
func serverLine(text string) string {
	line := ""
	for _, sentence := range serverSentences(tidyServerText(text)) {
		short, rest := shortLinks(sentence)
		hasLink := rest != sentence
		if rest == "" || (hasLink && line != "" && utf8.RuneCountInString(rest) < serverLabelRunes) {
			continue
		}
		switch {
		case line == "":
		case strings.IndexByte(".!?:,", line[len(line)-1]) >= 0:
			line += " "
		default:
			line += " · "
		}
		line += short
	}
	return line
}

// serverMatches reports whether a server's name, text or address has the search in it; query is in lower case.
func serverMatches(e *network.ServerEntry, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(e.Name), query) || strings.Contains(strings.ToLower(e.Description), query) ||
		strings.Contains(strings.ToLower(serverAddress(e)), query)
}

// serverAddress is where a server is, as the player would type it.
func serverAddress(e *network.ServerEntry) string {
	_, address, _ := strings.Cut(serverID(e), "://")
	if address == "" {
		return serverID(e)
	}
	return address
}

// aboutServer is the text of a row. While searching it starts near the word that was found.
func (a *App) aboutServer(row *serverRow, isNarrow bool) string {
	line := serverLine(row.entry.Description)
	query := strings.ToLower(strings.TrimSpace(a.lobby.search))
	if query != "" {
		at := strings.Index(strings.ToLower(line), query)
		if at < 0 {
			if all := strings.ReplaceAll(tidyServerText(row.entry.Description), "\n", " "); strings.Contains(strings.ToLower(all), query) {
				line, at = all, strings.Index(strings.ToLower(all), query)
			}
		}
		ahead := serverFoundAhead
		if isNarrow {
			ahead = serverFoundAheadNarrow
		}
		if at > ahead && at <= len(line) {
			line = "… " + line[strings.LastIndexByte(line[:at-serverFoundLead], ' ')+1:]
		}
	}
	if line == "" {
		return row.visit
	}
	return line
}

// visitedWhen says how long ago a visit was.
func visitedWhen(now, at time.Time) string {
	const (
		day  = 24 * time.Hour
		week = 7
	)
	midnight := func(t time.Time) time.Time {
		y, m, d := t.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	days := int(midnight(now).Sub(midnight(at)) / day)
	switch {
	case days <= 0:
		return "today"
	case days == 1:
		return "yesterday"
	case days < week:
		return fmt.Sprintf("%d days ago", days)
	case days < 2*week:
		return "last week"
	case days < 5*week:
		return fmt.Sprintf("%d weeks ago", days/week)
	case at.Year() == now.Year():
		return "in " + at.Month().String()
	}
	return at.Format("in January 2006")
}

// cutText shortens text to w pixels in the current face and reports whether it had to.
func cutText(c *uikit.Ctx, text string, w int32, isBold bool) (string, bool) {
	face := c.Fonts.ChromeFace()
	width := func(s string) int32 {
		w, _ := c.Text.FontWidth(face, s, isBold)
		return w
	}
	runes := []rune(text)
	// No letter is this narrow on average, so a long text is not measured as a whole.
	const narrowestRune = 2
	isCut := len(runes) > int(w/narrowestRune)
	if isCut {
		runes = runes[:max(w/narrowestRune, 0)]
	}
	if !isCut && width(text) <= w {
		return text, false
	}
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if width(strings.TrimRight(string(runes[:mid]), " ")+uikit.TruncateEllipsis) <= w {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimRight(string(runes[:lo]), " ") + uikit.TruncateEllipsis, true
}

// foundSpan is where the search is in a drawn text, in pixels; empty when it is not in it.
func foundSpan(c *uikit.Ctx, text, query string, isBold bool) textSpan {
	lower := strings.ToLower(text)
	at := strings.Index(lower, query)
	if query == "" || at < 0 || len(lower) != len(text) {
		return textSpan{}
	}
	x0, _ := c.Text.FontWidth(c.Fonts.ChromeFace(), text[:at], isBold)
	x1, _ := c.Text.FontWidth(c.Fonts.ChromeFace(), text[:at+len(query)], isBold)
	return textSpan{x0, x1}
}
