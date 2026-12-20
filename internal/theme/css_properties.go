package theme

import "strings"

func knownCSSProperty(prop string) bool {
	if strings.HasPrefix(prop, "--") {
		return len(prop) > len("--")
	}
	switch prop {
	case "width", "height", "min-width", "min-height", "max-width", "max-height",
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"border", "border-top", "border-right", "border-bottom", "border-left",
		"border-width", "border-style", "border-color",
		"border-top-width", "border-top-style", "border-top-color",
		"border-right-width", "border-right-style", "border-right-color",
		"border-bottom-width", "border-bottom-style", "border-bottom-color",
		"border-left-width", "border-left-style", "border-left-color",
		"border-radius", "border-top-left-radius", "border-top-right-radius",
		"border-bottom-left-radius", "border-bottom-right-radius", "aspect-ratio", "box-shadow",
		"outline", "outline-width", "outline-style", "outline-color", "outline-offset",
		"box-sizing", "display", "content", "flex-direction", "flex-wrap", "flex", "flex-grow",
		"flex-shrink", "flex-basis", "justify-content", "align-items", "align-self", "gap",
		"grid-template-columns", "grid-template-rows", "grid-template-areas", "grid-area",
		"grid-row", "grid-column", "grid-auto-rows", "grid-auto-columns", "position",
		"inset", "top", "right", "bottom", "left", "z-index", "overflow", "overflow-x", "overflow-y", "contain",
		"scrollbar-width", "scrollbar-color", "scrollbar-gutter", "scroll-behavior",
		"background", "background-color", "background-image", "background-repeat", "background-size",
		"background-position", "border-image", "border-image-source", "border-image-slice",
		"border-image-width", "border-image-outset", "border-image-repeat", "object-fit",
		"object-position", "image-rendering", "caret-color", "accent-color", "line-height",
		"opacity", "color", "font", "font-family", "font-size", "font-weight", "font-style",
		"font-stretch", "font-variant", "text-align", "text-overflow", "white-space", "text-shadow",
		"transition", "transition-property", "transition-duration", "transition-timing-function",
		"transition-delay", "animation", "animation-name", "animation-duration",
		"animation-timing-function", "animation-delay", "animation-iteration-count",
		"animation-direction", "animation-fill-mode", "animation-play-state", "translate", "scale", "transform", "transform-origin", "-ao-resize-edge":
		return true
	default:
		return false
	}
}

func knownFontFaceProperty(prop string) bool {
	if strings.HasPrefix(prop, "--") {
		return knownCSSProperty(prop)
	}
	switch prop {
	case "font-family", "font-style", "font-weight", "font-stretch", "font-variant",
		"src", "unicode-range", "font-display", "ascent-override", "descent-override", "line-gap-override":
		return true
	default:
		return false
	}
}

func knownKeyframeProperty(prop string) bool {
	switch prop {
	case "opacity", "color", "background", "background-color", "border-color", "caret-color", "accent-color",
		"width", "height", "min-width", "min-height", "max-width", "max-height",
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"border-width", "border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
		"border-radius", "inset", "top", "right", "bottom", "left", "line-height", "font-size",
		"translate", "scale", "transform", "transform-origin", "box-shadow", "text-shadow",
		"background-size", "background-position", "object-position", "flex-grow", "flex-shrink":
		return true
	default:
		return false
	}
}
