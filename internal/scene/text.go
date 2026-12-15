package scene

// ExtColorCodes lists consumed `\c<letter>` codes; 'r' is rainbow, and 'b', 'i', 'c' stay clear of other markup.
const ExtColorCodes = "pmtlgokv"

// StyleRun styles a span of the clean runes; runs partition the message. A literal AO2 delimiter needs a leading `\`.
type StyleRun struct {
	Len    int  // clean runes covered
	Color  int  // palette index, ColorDefault / ColorRainbow, or ColorExtBase+code
	Bold   bool // \b
	Italic bool // \i
}
