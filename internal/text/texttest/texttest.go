// Package texttest builds a text.System for tests.
package texttest

import (
	"encoding/binary"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// New starts a System and closes it when the test ends, or skips the test when the font library is missing.
func New(tb testing.TB) *text.System {
	tb.Helper()
	sys, err := text.New()
	if err != nil {
		tb.Skipf("SDL_ttf unavailable: %v", err)
	}
	tb.Cleanup(sys.Close)
	return sys
}

// FaceLineSpacing stands in for a render.LineSpacing in tests that open faces by hand: the glyph box, raised to the
// face's own line skip.
func FaceLineSpacing(face *ttf.Font) int32 {
	if face == nil {
		return 0
	}
	return int32(max(face.Height(), face.LineSkip()))
}

// gapUnitsPerEmSample is the hhea lineGap, in design units, that LeadingFont writes (Go Regular has 2048 units per em):
// about 24% of an em, far above hinting's one-pixel rounding and near a real design (Calibri's is about 22%).
const gapUnitsPerEmSample = 500

// LeadingFont is Go Regular with a designer's inter-line gap written into its hhea table, so its line skip exceeds its
// glyph box.
func LeadingFont(tb testing.TB) []byte {
	tb.Helper()
	data := append([]byte(nil), goregular.TTF...)
	// sfnt offset table: numTables at +4, then 16-byte records of {tag, checkSum, offset, length} from +12. hhea's
	// lineGap is the int16 at hhea+8 (after version, ascender, descender).
	const (
		numTablesOff  = 4
		tableRecsOff  = 12
		tableRecSize  = 16
		tableOffField = 8
		hheaLineGap   = 8
	)
	n := int(binary.BigEndian.Uint16(data[numTablesOff : numTablesOff+2]))
	for i := range n {
		rec := tableRecsOff + i*tableRecSize
		if string(data[rec:rec+4]) != "hhea" {
			continue
		}
		off := int(binary.BigEndian.Uint32(data[rec+tableOffField : rec+tableOffField+4]))
		binary.BigEndian.PutUint16(data[off+hheaLineGap:off+hheaLineGap+2], uint16(int16(gapUnitsPerEmSample)))
		return data
	}
	tb.Fatal("Go Regular has no hhea table")
	return nil
}
