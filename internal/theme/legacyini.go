package theme

import (
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
)

const (
	OverlayFXCap          = 128
	OverlayFXIndexScanCap = 512
	OverlayFXNameLen      = 64
	overlayFXVersion2     = 2
	overlayBoolTrue       = "true"
	overlayFXIconDir      = "icons"
)

var overlayImageExts = [...]string{".webp", ".apng", ".gif", ".png"}

// OverlayLayer is AO2's effect parenting layer (courtroom.cpp:3216-3237).
type OverlayLayer uint8

const (
	OverlayLayerChat OverlayLayer = iota
	OverlayLayerBehind
	OverlayLayerCharacter
	OverlayLayerOver
)

func (l OverlayLayer) String() string {
	switch l {
	case OverlayLayerBehind:
		return "behind"
	case OverlayLayerCharacter:
		return "character"
	case OverlayLayerOver:
		return "over"
	default:
		return "chat"
	}
}

type overlayFXProp int

const (
	fxPropSound overlayFXProp = iota
	fxPropCull
	fxPropLayer
	fxPropLoop
	fxPropMaxDuration
	fxPropRespectFlip
	fxPropRespectOffset
	fxPropScaling
	fxPropSticky
	fxPropStretch
	overlayFXPropCount
)

var overlayFXPropKeys = [overlayFXPropCount]string{
	fxPropSound: "sound", fxPropCull: "cull", fxPropLayer: "layer", fxPropLoop: "loop",
	fxPropMaxDuration: "max_duration", fxPropRespectFlip: "respect_flip", fxPropRespectOffset: "respect_offset",
	fxPropScaling: "scaling", fxPropSticky: "sticky", fxPropStretch: "stretch",
}

// OverlayFX is one legacy effects.ini entry, before conversion to an Effect document.
type OverlayFX struct {
	Name                                                    string
	Sound                                                   string
	Scaling                                                 string
	Layer                                                   OverlayLayer
	Loop, Cull, Stretch, RespectFlip, RespectOffset, Sticky bool
	MaxFrameMS                                              int
	raw                                                     [overlayFXPropCount]string
}

func (f OverlayFX) Raw(key string) string {
	for index, candidate := range overlayFXPropKeys {
		if candidate == key {
			return f.raw[index]
		}
	}
	return ""
}

func (f OverlayFX) coerce() OverlayFX {
	f.Sound = f.raw[fxPropSound]
	f.Scaling = f.raw[fxPropScaling]
	f.Stretch = strings.HasPrefix(f.raw[fxPropStretch], overlayBoolTrue)
	f.Loop = strings.HasPrefix(f.raw[fxPropLoop], overlayBoolTrue)
	f.Cull = strings.HasPrefix(f.raw[fxPropCull], overlayBoolTrue)
	f.RespectFlip = strings.HasPrefix(f.raw[fxPropRespectFlip], overlayBoolTrue)
	f.RespectOffset = f.raw[fxPropRespectOffset] == overlayBoolTrue
	f.Sticky = strings.HasPrefix(f.raw[fxPropSticky], overlayBoolTrue)
	f.MaxFrameMS = parse.AtoiOr(f.raw[fxPropMaxDuration], 0)
	if f.MaxFrameMS < 0 {
		f.MaxFrameMS = 0
	}
	f.Layer = parseOverlayLayer(f.raw[fxPropLayer])
	return f
}

func parseOverlayLayer(raw string) OverlayLayer {
	switch strings.ToLower(raw) {
	case "behind":
		return OverlayLayerBehind
	case "character":
		return OverlayLayerCharacter
	case "over":
		return OverlayLayerOver
	default:
		return OverlayLayerChat
	}
}

// ParseOverlayFX reads numeric v2 groups or migrates flat v1 keys in memory.
func ParseOverlayFX(r io.Reader) ([]OverlayFX, error) {
	ini, err := ParseINI(r)
	if err != nil {
		return nil, err
	}
	if major, _ := ini.GetSection("version", "major"); parse.AtoiOr(major, 0) < overlayFXVersion2 {
		return migrateOverlayFXV1(ini), nil
	}
	out := make([]OverlayFX, 0, OverlayFXCap)
	for index := 0; index < OverlayFXIndexScanCap && len(out) < OverlayFXCap; index++ {
		group := strconv.Itoa(index)
		name, ok := ini.GetSection(group, "name")
		if !ok || name == "" || len(name) > OverlayFXNameLen {
			continue
		}
		fx := OverlayFX{Name: name}
		for prop := overlayFXProp(0); prop < overlayFXPropCount; prop++ {
			fx.raw[prop], _ = ini.GetSection(group, overlayFXPropKeys[prop])
		}
		out = append(out, fx.coerce())
	}
	return out, nil
}

var overlayFXV1Props = [...]string{"sound", "scaling", "stretch", "ignore_offset", "under_chatbox"}

func migrateOverlayFXV1(ini *INI) []OverlayFX {
	rootKeys := ini.SectionKeys("")
	names := make([]string, 0, len(rootKeys))
	for key := range rootKeys {
		if !overlayFXV1IsProperty(key) {
			names = append(names, key)
		}
	}
	sort.Strings(names)
	out := make([]OverlayFX, 0, len(names))
	for _, name := range names {
		if len(out) >= OverlayFXCap {
			break
		}
		if name == "" || len(name) > OverlayFXNameLen {
			continue
		}
		fx := OverlayFX{Name: name}
		fx.raw[fxPropSound] = rootKeys[name]
		fx.raw[fxPropCull] = "true"
		fx.raw[fxPropLayer] = "character"
		if name == "realization" {
			fx.raw[fxPropStretch] = "true"
			fx.raw[fxPropLayer] = "chat"
		}
		for _, prop := range overlayFXV1Props {
			value, ok := rootKeys[name+"_"+prop]
			if !ok {
				continue
			}
			switch prop {
			case "under_chatbox":
				fx.raw[fxPropLayer] = "character"
			case "sound":
				fx.raw[fxPropSound] = value
			case "scaling":
				fx.raw[fxPropScaling] = value
			case "stretch":
				fx.raw[fxPropStretch] = value
			}
		}
		out = append(out, fx.coerce())
	}
	return out
}

func overlayFXV1IsProperty(key string) bool {
	for _, prop := range overlayFXV1Props {
		if head, found := strings.CutSuffix(key, "_"+prop); found && head != "" {
			return true
		}
	}
	return false
}
