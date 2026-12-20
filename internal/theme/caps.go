package theme

const (
	maxThemeFiles     = 1024
	maxThemeFileBytes = 1 << 20
	// MaxThemeFileBytes is the markup and CSS read limit shared with bundle inspection.
	MaxThemeFileBytes  = maxThemeFileBytes
	maxThemeBytes      = 64 << 20
	maxProblems        = 200
	maxMarkupDepth     = 64
	maxRules           = 8192
	maxSelectorParts   = 32
	maxSelectorNesting = 32
	// LayoutFileName is the required top file of a version 2 theme.
	LayoutFileName   = "layout.html"
	themeFormatMajor = 2
)
