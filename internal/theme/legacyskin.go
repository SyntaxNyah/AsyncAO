package theme

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"testing/fstest"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
)

const (
	legacyDesignFile        = "courtroom_design.ini"
	legacyFontsFile         = "courtroom_fonts.ini"
	legacyChatConfigFile    = "chat_config.ini"
	legacyViewportWidth     = 256
	legacyViewportHeight    = 192
	legacyRectFields        = 4
	legacyColorChannels     = 3
	legacyColorCount        = 10
	legacyPercentBase       = 100
	legacyFloatBits         = 64
	legacyPercentPrecision  = 6
	legacyChannelMax        = 255
	legacyDefaultFontFamily = "Arial"
	legacyDefaultFontSize   = 16
	legacyGeneratedFiles    = 2
)

// legacyRect is one AO2 design rectangle. Its table names the stock values' meaning.
type legacyRect struct {
	X, Y, W, H int
}

// Stock rectangles from AsyncAO's existing AO2 default-theme geometry. AO2 has no
// built-in chat_arrow rectangle: a missing key hides the arrow (courtroom.cpp:3394-3398).
//
//nolint:mnd // The named AO2 geometry table and its source give every value its meaning.
var legacyStockRects = map[string]legacyRect{
	"ao2_chatbox": {X: 0, Y: 114, W: 256, H: 78},
	"showname":    {X: 1, Y: 0, W: 46, H: 15},
	"message":     {X: 10, Y: 13, W: 242, H: 57},
}

var legacySoundExtensions = [...]string{".opus", ".ogg", ".wav", ".mp3"}

// ReadLegacySkin converts one AO2 misc chat folder to the same document new skins use.
func ReadLegacySkin(fsys fs.FS) (*Skin, []Problem) {
	r := newDocumentReader(fsys, maxSkinBytes)
	design := readLegacyINI(r, legacyDesignFile)
	fonts := readLegacyINI(r, legacyFontsFile)
	chatConfig := readLegacyINI(r, legacyChatConfigFile)
	box := legacyDesignRect(design, "ao2_chatbox")
	showname := legacyDesignRect(design, "showname")
	message := legacyDesignRect(design, "message")
	arrow, arrowOK := legacyDesignRectOK(design, "chat_arrow")
	chatImage := findLegacyImage(fsys, "chat", "chatbox", "chatblank")
	blankImage := findLegacyImage(fsys, "chatblank")
	arrowImage := findLegacyImage(fsys, "chat_arrow")
	css := legacySkinCSS(design, fonts, box, showname, message, arrow, arrowOK, chatImage, blankImage, arrowImage)
	html := legacySkinHTML(fsys, arrowOK)
	overlay := legacySkinFS{base: fsys, cached: r.files, generated: fstest.MapFS{
		skinMarkupFile: &fstest.MapFile{Data: []byte(html)},
		skinStyleFile:  &fstest.MapFile{Data: []byte(css)},
	}}
	preloaded := readLegacyGenerated(r, overlay)
	skin, problems := readSkin(overlay, maxSkinBytes-r.bytes, preloaded)
	skin.Legacy = true
	skin.Colors = legacySkinColors(chatConfig)
	var all problemCollector
	all.addProblems(r.probs.list)
	all.addProblems(problems)
	return skin, all.list
}

func (c *problemCollector) addProblems(problems []Problem) {
	for _, problem := range problems {
		c.add(problem.Pos, problem.Kind, problem.Msg)
	}
}

var _ fs.FS = legacySkinFS{}

type legacySkinFS struct {
	base      fs.FS
	cached    map[string][]byte
	generated fstest.MapFS
}

func (f legacySkinFS) Open(name string) (fs.File, error) {
	if _, ok := f.generated[name]; ok {
		return f.generated.Open(name)
	}
	if data, ok := f.cached[name]; ok {
		return fstest.MapFS{name: &fstest.MapFile{Data: data}}.Open(name)
	}
	if f.base == nil {
		return nil, fs.ErrNotExist
	}
	return f.base.Open(name)
}

func (f legacySkinFS) SkinFromServer() bool {
	source, ok := f.base.(SkinSource)
	return ok && source.SkinFromServer()
}

func readLegacyGenerated(r *documentReader, files legacySkinFS) map[string][]byte {
	preloaded := make(map[string][]byte, legacyGeneratedFiles)
	for _, name := range []string{skinMarkupFile, skinStyleFile} {
		file, err := files.Open(name)
		if err != nil {
			r.probs.error(documentPos(name), err.Error())
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxThemeFileBytes+1))
		closeErr := file.Close()
		switch {
		case readErr != nil:
			r.probs.error(documentPos(name), readErr.Error())
		case closeErr != nil:
			r.probs.error(documentPos(name), closeErr.Error())
		case len(data) > maxThemeFileBytes:
			r.probs.error(documentPos(name), name+" exceeds maxThemeFileBytes")
		default:
			preloaded[name] = data
		}
	}
	return preloaded
}

func readLegacyINI(r *documentReader, name string) *INI {
	data, ok := r.read(name, false, maxThemeFileBytes)
	if !ok {
		return &INI{}
	}
	ini, err := ParseINI(bytes.NewReader(data))
	if err != nil {
		r.probs.error(documentPos(name), err.Error())
		return &INI{}
	}
	return ini
}

func legacyDesignRect(ini *INI, key string) legacyRect {
	rect, _ := legacyDesignRectOK(ini, key)
	return rect
}

func legacyDesignRectOK(ini *INI, key string) (legacyRect, bool) {
	stock, hasStock := legacyStockRects[key]
	raw, ok := ini.Get(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return stock, hasStock
	}
	fields := strings.Split(raw, ",")
	if len(fields) < legacyRectFields {
		return legacyRect{W: -1, H: -1}, false
	}
	rect := legacyRect{
		X: parse.AtoiOr(strings.TrimSpace(fields[0]), 0),
		Y: parse.AtoiOr(strings.TrimSpace(fields[1]), 0),
		W: parse.AtoiOr(strings.TrimSpace(fields[2]), 0),
		H: parse.AtoiOr(strings.TrimSpace(fields[3]), 0),
	}
	return rect, rect.W >= 0 && rect.H >= 0
}

func legacySkinCSS(design, fonts *INI, box, showname, message, arrow legacyRect, arrowOK bool, chatImage, blankImage, arrowImage string) string {
	var css strings.Builder
	css.WriteString("chatbox { position: absolute; ")
	fmt.Fprintf(&css, "inset: %s %s %s %s; ", legacyViewportPercent(box.Y, legacyViewportHeight), legacyViewportPercent(legacyViewportWidth-box.X-box.W, legacyViewportWidth), legacyViewportPercent(legacyViewportHeight-box.Y-box.H, legacyViewportHeight), legacyViewportPercent(box.X, legacyViewportWidth))
	if chatImage != "" {
		fmt.Fprintf(&css, "background-image: url(%s); background-size: 100%% 100%%; ", strconv.Quote(chatImage))
	}
	always := legacyINIValue(design, "chatbox_always_show")
	if always != "1" && !strings.HasPrefix(always, "true") {
		css.WriteString("} chatbox.idle { display: none; ")
	}
	css.WriteString("} ")
	if blankImage != "" && blankImage != chatImage {
		fmt.Fprintf(&css, "chatbox.no-showname { background-image: url(%s); } ", strconv.Quote(blankImage))
	}
	writeLegacyRectCSS(&css, "showname", showname, box)
	writeLegacyFontCSS(&css, "showname", fonts)
	css.WriteString("text-align: " + legacyShownameAlign(design) + "; } ")
	writeLegacyRectCSS(&css, "message", message, box)
	writeLegacyFontCSS(&css, "message", fonts)
	css.WriteString("} ")
	if arrowOK {
		writeLegacyRectCSS(&css, "arrow", arrow, box)
		if arrowImage != "" {
			fmt.Fprintf(&css, "background-image: url(%s); background-size: 100%% 100%%; ", strconv.Quote(arrowImage))
		}
		css.WriteString("} ")
	}
	return css.String()
}

func writeLegacyRectCSS(css *strings.Builder, tag string, rect, box legacyRect) {
	fmt.Fprintf(css, "%s { position: absolute; left: %s; top: %s; width: %s; height: %s; ", tag,
		legacyChildPercent(rect.X, box.W), legacyChildPercent(rect.Y, box.H), legacyChildPercent(rect.W, box.W), legacyChildPercent(rect.H, box.H))
}

func writeLegacyFontCSS(css *strings.Builder, id string, fonts *INI) {
	// courtroom.cpp:1215-1282: empty family = Arial, missing colour = black,
	// and only _bold = 1 selects bold. Empty sizes use AsyncAO's default body size.
	size := 0
	if raw, ok := fonts.Get(id); ok {
		size = parse.AtoiOr(raw, 0)
	}
	family := legacyDefaultFontFamily
	if raw, ok := fonts.Get(id + "_font"); ok && raw != "" {
		family = raw
	}
	color := RGB{}
	if raw, ok := fonts.Get(id + "_color"); ok {
		color = legacyRGB(raw, color)
	}
	weight := "400"
	if raw, ok := fonts.Get(id + "_bold"); ok && raw == "1" {
		weight = "700"
	}
	fmt.Fprintf(css, "font-size: %s; font-family: %s; font-weight: %s; color: %s; ", legacyFontSize(size), strconv.Quote(family), weight, legacyCSSColor(color))
}

func legacySkinHTML(fsys fs.FS, arrowOK bool) string {
	var html strings.Builder
	html.WriteString(`<chatbox><showname></showname><message></message>`)
	if arrowOK {
		html.WriteString(`<arrow></arrow>`)
	}
	html.WriteString(`</chatbox>`)
	for _, name := range []string{"objection", "holdit", "takethat"} {
		image := findLegacyImage(fsys, name)
		if image == "" {
			continue
		}
		fmt.Fprintf(&html, `<shout name="%s" src="%s"`, name, image)
		if sound := findLegacySound(fsys, name); sound != "" {
			fmt.Fprintf(&html, ` sound="%s"`, sound)
		}
		html.WriteString(`></shout>`)
	}
	for _, lines := range []SkinSpeedlines{{Side: "pro", Src: "prosecution_speedlines"}, {Side: "def", Src: "defense_speedlines"}} {
		if image := findLegacyImage(fsys, lines.Src); image != "" {
			fmt.Fprintf(&html, `<speedlines side="%s" src="%s"></speedlines>`, lines.Side, image)
		}
	}
	return html.String()
}

func legacySkinColors(ini *INI) []SkinColor {
	colors := make([]SkinColor, legacyColorCount)
	for index := range colors {
		prefix := "c" + strconv.Itoa(index)
		color := SkinColor{Index: index, Color: RGB{R: legacyChannelMax, G: legacyChannelMax, B: legacyChannelMax}, Talking: true}
		if raw, ok := ini.Get(prefix); ok {
			color.Color = legacyRGB(raw, color.Color)
		}
		color.Start, _ = ini.Get(prefix + "_start")
		color.End, _ = ini.Get(prefix + "_end")
		color.Name, _ = ini.Get(prefix + "_name")
		if raw, ok := ini.Get(prefix + "_remove"); ok {
			color.Remove = raw == "1"
		}
		if raw, ok := ini.Get(prefix + "_talking"); ok {
			color.Talking = raw != "0"
		}
		colors[index] = color
	}
	return colors
}

func findLegacyImage(fsys fs.FS, stems ...string) string {
	for _, stem := range stems {
		for _, ext := range overlayImageExts {
			name := stem + ext
			if legacyRegularFile(fsys, name) {
				return name
			}
		}
	}
	return ""
}

func findLegacySound(fsys fs.FS, stem string) string {
	for _, ext := range legacySoundExtensions {
		name := stem + ext
		if legacyRegularFile(fsys, name) {
			return name
		}
	}
	return ""
}

func legacyRegularFile(fsys fs.FS, name string) bool {
	if fsys == nil {
		return false
	}
	info, err := fs.Stat(fsys, name)
	return err == nil && info.Mode().IsRegular()
}

func legacyINIValue(ini *INI, key string) string {
	value, _ := ini.Get(key)
	return strings.TrimSpace(value)
}

func legacyShownameAlign(ini *INI) string {
	switch strings.ToLower(legacyINIValue(ini, "showname_align")) {
	case "center", "justify":
		return "center"
	case "right":
		return "right"
	default:
		return "left"
	}
}

func legacyViewportPercent(value, total int) string {
	return legacyPercent(float64(value) / float64(total))
}

func legacyChildPercent(value, total int) string {
	if total == 0 {
		return "0%"
	}
	return legacyPercent(float64(value) / float64(total))
}

func legacyPercent(ratio float64) string {
	return strconv.FormatFloat(ratio*legacyPercentBase, 'f', legacyPercentPrecision, legacyFloatBits) + "%"
}

func legacyFontSize(size int) string {
	if size <= 0 {
		size = legacyDefaultFontSize
	}
	return strconv.FormatFloat(float64(size)/legacyViewportHeight*legacyPercentBase, 'f', legacyPercentPrecision, legacyFloatBits) + "cqh"
}

func legacyRGB(raw string, fallback RGB) RGB {
	fields := strings.Split(raw, ",")
	if len(fields) < legacyColorChannels {
		return fallback
	}
	return RGB{
		R: legacyChannel(parse.AtoiOr(strings.TrimSpace(fields[0]), 0)),
		G: legacyChannel(parse.AtoiOr(strings.TrimSpace(fields[1]), 0)),
		B: legacyChannel(parse.AtoiOr(strings.TrimSpace(fields[2]), 0)),
	}
}

func legacyChannel(value int) uint8 {
	if value < 0 {
		return 0
	}
	if value > legacyChannelMax {
		return legacyChannelMax
	}
	return uint8(value)
}

func legacyCSSColor(color RGB) string {
	return fmt.Sprintf("rgb(%d, %d, %d)", color.R, color.G, color.B)
}
