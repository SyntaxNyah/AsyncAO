package theme

import (
	"strings"
	"unicode/utf8"
)

// TokenKind is the lexical kind of a CSS token.
type TokenKind uint8

const (
	TokenInvalid TokenKind = iota
	TokenIdent
	TokenString
	TokenNumber
	TokenHash
	TokenFunction
	TokenAt
	TokenDelim
)

// Token is one raw CSS token. Text includes quotes, units, '#', '@' and a
// function's opening parenthesis, so no source spelling is lost.
type Token struct {
	Kind        TokenKind
	Text        string
	Pos         Pos
	SpaceBefore bool
}

type cssLexer struct {
	file   string
	src    []byte
	offset int
	cursor sourceCursor
	probs  *problemCollector
}

func lexCSS(file string, src []byte, probs *problemCollector) ([]Token, Pos) {
	l := cssLexer{file: file, src: src, cursor: newSourceCursor(file), probs: probs}
	var tokens []Token
	space := false
	for l.offset < len(l.src) {
		if isCSSSpace(l.src[l.offset]) {
			space = true
			l.advance(1)
			continue
		}
		if l.hasPrefix("/*") {
			start := l.cursor.pos()
			l.advance(cssCommentOpenLen)
			closed := false
			for l.offset < len(l.src) {
				if l.hasPrefix("*/") {
					l.advance(cssCommentCloseLen)
					closed = true
					break
				}
				l.advance(1)
			}
			if !closed {
				l.probs.error(start, "unterminated CSS comment")
			}
			space = true
			continue
		}

		start := l.cursor.pos()
		spaceBefore := space
		space = false
		tok := l.nextToken()
		tok.Pos = start
		tok.SpaceBefore = spaceBefore
		tokens = append(tokens, tok)
	}
	return tokens, l.cursor.pos()
}

const (
	cssCommentOpenLen  = 2
	cssCommentCloseLen = 2
	maxCSSEscapeHex    = 6
)

func (l *cssLexer) nextToken() Token {
	c := l.src[l.offset]
	switch {
	case c == '\'' || c == '"':
		return Token{Kind: TokenString, Text: l.readString()}
	case c == '#':
		return l.readHash()
	case c == '@':
		return l.readAt()
	case isCSSNumberStart(l.src, l.offset):
		return Token{Kind: TokenNumber, Text: l.readNumber()}
	case isCSSIdentStart(l.src, l.offset):
		name := l.readIdent()
		if l.offset < len(l.src) && l.src[l.offset] == '(' {
			l.advance(1)
			return Token{Kind: TokenFunction, Text: name + "("}
		}
		return Token{Kind: TokenIdent, Text: name}
	default:
		_, size := utf8.DecodeRune(l.src[l.offset:])
		text := string(l.src[l.offset : l.offset+size])
		l.advance(size)
		return Token{Kind: TokenDelim, Text: text}
	}
}

func (l *cssLexer) readString() string {
	start := l.offset
	quote := l.src[l.offset]
	l.advance(1)
	closed := false
	newlineReported := false
	for l.offset < len(l.src) {
		c := l.src[l.offset]
		if c == quote {
			l.advance(1)
			closed = true
			break
		}
		if c == '\\' {
			l.advance(1)
			if l.offset < len(l.src) {
				l.advance(1)
			}
			continue
		}
		if (c == '\n' || c == '\r') && !newlineReported {
			l.probs.error(l.cursor.pos(), "newline in CSS string")
			newlineReported = true
		}
		l.advance(1)
	}
	if !closed {
		l.probs.error(l.cursor.pos(), "unterminated CSS string")
	}
	return string(l.src[start:l.offset])
}

func (l *cssLexer) readHash() Token {
	start := l.offset
	l.advance(1)
	if l.offset >= len(l.src) || !isCSSIdentByte(l.src[l.offset]) {
		return Token{Kind: TokenDelim, Text: string(l.src[start:l.offset])}
	}
	l.readIdentBody()
	return Token{Kind: TokenHash, Text: string(l.src[start:l.offset])}
}

func (l *cssLexer) readAt() Token {
	start := l.offset
	l.advance(1)
	if l.offset >= len(l.src) || !isCSSIdentStart(l.src, l.offset) {
		return Token{Kind: TokenDelim, Text: string(l.src[start:l.offset])}
	}
	l.readIdent()
	return Token{Kind: TokenAt, Text: string(l.src[start:l.offset])}
}

func (l *cssLexer) readNumber() string {
	start := l.offset
	if l.src[l.offset] == '+' || l.src[l.offset] == '-' {
		l.advance(1)
	}
	for l.offset < len(l.src) && isCSSDigit(l.src[l.offset]) {
		l.advance(1)
	}
	if l.offset+1 < len(l.src) && l.src[l.offset] == '.' && isCSSDigit(l.src[l.offset+1]) {
		l.advance(1)
		for l.offset < len(l.src) && isCSSDigit(l.src[l.offset]) {
			l.advance(1)
		}
	}
	if l.offset < len(l.src) && (l.src[l.offset] == 'e' || l.src[l.offset] == 'E') {
		end := l.offset + 1
		if end < len(l.src) && (l.src[end] == '+' || l.src[end] == '-') {
			end++
		}
		digits := end
		for end < len(l.src) && isCSSDigit(l.src[end]) {
			end++
		}
		if end > digits {
			l.advance(end - l.offset)
		}
	}
	if l.offset < len(l.src) && l.src[l.offset] == '%' {
		l.advance(1)
	} else if l.offset < len(l.src) && isCSSIdentStart(l.src, l.offset) {
		l.readIdentBody()
	}
	return string(l.src[start:l.offset])
}

func (l *cssLexer) readIdent() string {
	start := l.offset
	l.readIdentBody()
	return string(l.src[start:l.offset])
}

func (l *cssLexer) readIdentBody() {
	for l.offset < len(l.src) {
		c := l.src[l.offset]
		if isCSSIdentByte(c) {
			l.advance(1)
			continue
		}
		if c == '\\' {
			l.readEscape()
			continue
		}
		break
	}
}

func (l *cssLexer) readEscape() {
	l.advance(1)
	if l.offset >= len(l.src) {
		return
	}
	hex := 0
	for l.offset < len(l.src) && hex < maxCSSEscapeHex && isCSSHex(l.src[l.offset]) {
		l.advance(1)
		hex++
	}
	if hex > 0 {
		if l.offset < len(l.src) && isCSSSpace(l.src[l.offset]) {
			l.advance(1)
		}
		return
	}
	l.advance(1)
}

func (l *cssLexer) hasPrefix(s string) bool {
	return len(l.src)-l.offset >= len(s) && string(l.src[l.offset:l.offset+len(s)]) == s
}

func (l *cssLexer) advance(n int) {
	l.cursor.advance(l.src[l.offset : l.offset+n])
	l.offset += n
}

func isCSSSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\n', '\f':
		return true
	default:
		return false
	}
}

func isCSSDigit(b byte) bool { return b >= '0' && b <= '9' }

func isCSSHex(b byte) bool {
	return isCSSDigit(b) || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

func isCSSIdentByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || isCSSDigit(b) ||
		b == '-' || b == '_' || b >= utf8.RuneSelf
}

func isCSSIdentStart(src []byte, offset int) bool {
	if offset >= len(src) {
		return false
	}
	b := src[offset]
	if b == '\\' || b == '_' || b >= utf8.RuneSelf || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	if b != '-' || offset+1 >= len(src) {
		return false
	}
	next := src[offset+1]
	return next == '-' || next == '\\' || next == '_' || next >= utf8.RuneSelf ||
		next >= 'a' && next <= 'z' || next >= 'A' && next <= 'Z'
}

func isCSSNumberStart(src []byte, offset int) bool {
	if offset >= len(src) {
		return false
	}
	b := src[offset]
	if isCSSDigit(b) {
		return true
	}
	if b == '.' {
		return offset+1 < len(src) && isCSSDigit(src[offset+1])
	}
	if b != '+' && b != '-' {
		return false
	}
	if offset+1 >= len(src) {
		return false
	}
	next := src[offset+1]
	return isCSSDigit(next) || next == '.' && offset+2 < len(src) && isCSSDigit(src[offset+2])
}

func formatTokens(tokens []Token) string {
	var out strings.Builder
	for _, tok := range tokens {
		if tok.SpaceBefore && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(tok.Text)
	}
	return strings.TrimSpace(out.String())
}
