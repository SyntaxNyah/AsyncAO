package theme

// Pos is where a node, attribute, rule or declaration came from.
type Pos struct {
	File string
	Line int
	Col  int
}

// ProblemKind says whether a problem refuses the load or only goes to the report.
type ProblemKind uint8

const (
	ProblemError ProblemKind = iota
	ProblemNotice
)

// Problem is one load error or report entry.
type Problem struct {
	Pos  Pos
	Msg  string
	Kind ProblemKind
}

type problemCollector struct {
	list []Problem
}

func (p *problemCollector) add(pos Pos, kind ProblemKind, msg string) {
	if len(p.list) >= maxProblems {
		return
	}
	p.list = append(p.list, Problem{Pos: pos, Msg: msg, Kind: kind})
}

func (p *problemCollector) error(pos Pos, msg string) {
	p.add(pos, ProblemError, msg)
}

// sourceCursor tracks byte offsets as well as HTML/CSS's normalized newlines.
// Raw tokenizer slices can be reused by the next call, so callers pass a copy.
type sourceCursor struct {
	file   string
	offset int
	line   int
	col    int
	lastCR bool
}

func newSourceCursor(file string) sourceCursor {
	return sourceCursor{file: file, line: 1, col: 1}
}

func (c *sourceCursor) pos() Pos {
	return Pos{File: c.file, Line: c.line, Col: c.col}
}

func (c *sourceCursor) advance(data []byte) {
	for _, b := range data {
		c.offset++
		if c.lastCR {
			c.lastCR = false
			if b == '\n' {
				continue
			}
		}
		switch b {
		case '\n':
			c.line++
			c.col = 1
		case '\r':
			c.line++
			c.col = 1
			c.lastCR = true
		default:
			c.col++
		}
	}
}

func posAfter(pos Pos, data []byte) Pos {
	c := sourceCursor{file: pos.File, line: pos.Line, col: pos.Col}
	c.advance(data)
	return c.pos()
}
