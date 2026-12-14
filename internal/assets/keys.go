package assets

import "github.com/SyntaxNyah/AsyncAO/internal/media"

func classOf(t AssetType) media.Class {
	switch t {
	case AssetTypeCharIcon:
		return media.ClassCharIcon
	case AssetTypeCharSprite, AssetTypeShoutBubble:
		return media.ClassEmote
	case AssetTypeEmoteButton:
		return media.ClassEmotions
	case AssetTypeBackground, AssetTypeDeskOverlay:
		return media.ClassBackground
	case AssetTypeSFX:
		return media.ClassSFX
	case AssetTypeBlip:
		return media.ClassBlips
	case AssetTypeMusic:
		return media.ClassExact
	default:
		return media.ClassMisc
	}
}

func kindOf(t AssetType) media.Kind {
	if t == AssetTypeMusic {
		return media.KindStream
	}
	if t.IsAudio() {
		return media.KindSound
	}
	return media.KindImage
}

// ChainKey is the key a base is asked under; its formats and spellings are the media system's to find.
func ChainKey(base string, t AssetType) media.Key {
	return media.Key{Place: media.PlaceServer, Path: base, Kind: kindOf(t), Class: classOf(t), Tag: uint8(t)}
}

// ExactKey is the key for a complete URL, such as a music track: one file, no formats to try.
func ExactKey(url string, t AssetType) media.Key {
	k := ChainKey(url, t)
	k.Class = media.ClassExact
	return k
}

// RawKey is the key for a complete URL kept as bytes, such as a char.ini, never decoded.
func RawKey(url string) media.Key {
	return media.Key{Place: media.PlaceServer, Path: url, Kind: media.KindRaw, Class: media.ClassExact}
}
