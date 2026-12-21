// Package style compiles theme CSS and resolves it for markup nodes. It is SDL-free.
package style

import "github.com/SyntaxNyah/AsyncAO/internal/theme"

const boxSides = 4

// Unit is the unit of a Length.
type Unit uint8

const (
	Px Unit = iota
	Percent
	Em
	Rem
	Vw
	Vh
	Vmin
	Vmax
	Ch
	Ex
	Cqw
	Cqh
	Fr
	Auto
	MinContent
	MaxContent
	UnitNumber
)

// CalcOp is the operation between the two terms of a calc().
type CalcOp uint8

const (
	CalcAdd CalcOp = iota
	CalcSubtract
	CalcMin
	CalcMax
	CalcClamp
	CalcInterpolate
	CalcMultiply
	CalcDivide
)

// Calc is an unresolved calculation. Calculations that can be resolved without
// layout information are folded into Length itself.
type Calc struct {
	Op                 CalcOp
	Left, Right, Third Length
	Progress           float32
}

// Length is a logical length. Calc is non-nil only when layout must resolve a
// calculation that mixes units.
type Length struct {
	Value float32
	Unit  Unit
	Calc  *Calc
}

// Color is a straight-alpha RGBA colour.
type Color struct{ R, G, B, A uint8 }

// State bits a node can be in; selectors with pseudo-classes test them.
type State uint16

const (
	StateHover State = 1 << iota
	StateActive
	StateFocus
	StateChecked
	StateDisabled
	StateOpen
)

// Display is an element's display mode.
type Display uint8

const (
	DisplayBlock Display = iota
	DisplayFlex
	DisplayGrid
	DisplayNone
	DisplayInline
)

// BorderStyle is one border edge's line style.
type BorderStyle uint8

const (
	BorderNone BorderStyle = iota
	BorderSolid
	BorderDashed
	BorderDotted
	BorderDouble
)

// Position is an element's positioning mode.
type Position uint8

const (
	PositionStatic Position = iota
	PositionAbsolute
	PositionSticky
)

// Overflow is an element's overflow mode.
type Overflow uint8

const (
	OverflowVisible Overflow = iota
	OverflowHidden
	OverflowScroll
	OverflowAuto
	OverflowClip
)

// ScrollbarWidth is the CSS scrollbar-width keyword.
type ScrollbarWidth uint8

const (
	ScrollbarWidthAuto ScrollbarWidth = iota
	ScrollbarWidthThin
	ScrollbarWidthNone
)

// ScrollbarGutter controls whether the vertical scrollbar lane stays reserved.
type ScrollbarGutter uint8

const (
	ScrollbarGutterAuto ScrollbarGutter = iota
	ScrollbarGutterStable
)

// ScrollBehavior controls programmatic scrolling.
type ScrollBehavior uint8

const (
	ScrollBehaviorAuto ScrollBehavior = iota
	ScrollBehaviorSmooth
)

// ScrollbarColors is an optional CSS scrollbar-color pair. The booleans distinguish an unset colour from black.
type ScrollbarColors struct {
	Thumb, Track       Color
	ThumbSet, TrackSet bool
}

// Contain is a set of CSS containment flags.
type Contain uint8

const (
	ContainLayout Contain = 1 << iota
	ContainPaint
	ContainSize
	ContainInlineSize
	ContainStyle
)

const (
	ContainContent = ContainLayout | ContainPaint | ContainStyle
	ContainStrict  = ContainContent | ContainSize
)

// TextAlign is the inline alignment of text.
type TextAlign uint8

const (
	TextAlignLeft TextAlign = iota
	TextAlignCenter
	TextAlignRight
)

// WhiteSpace controls text wrapping.
type WhiteSpace uint8

const (
	WhiteSpaceNormal WhiteSpace = iota
	WhiteSpaceNowrap
)

// TextOverflow controls overflowing text.
type TextOverflow uint8

const (
	TextOverflowClip TextOverflow = iota
	TextOverflowEllipsis
)

// FontStyle is a font's slant.
type FontStyle uint8

const (
	FontStyleNormal FontStyle = iota
	FontStyleItalic
	FontStyleOblique
)

// ObjectFit controls how an image fits its box.
type ObjectFit uint8

const (
	ObjectFitFill ObjectFit = iota
	ObjectFitContain
	ObjectFitCover
	ObjectFitNone
	ObjectFitScaleDown
)

// ImageRendering controls image sampling.
type ImageRendering uint8

const (
	ImageRenderingAuto ImageRendering = iota
	ImageRenderingPixelated
)

// BackgroundRepeat controls background tiling.
type BackgroundRepeat uint8

const (
	BackgroundRepeatBoth BackgroundRepeat = iota
	BackgroundRepeatX
	BackgroundRepeatY
	BackgroundRepeatNone
)

// NineSliceRepeat controls border-image edge tiling.
type NineSliceRepeat uint8

const (
	NineSliceStretch NineSliceRepeat = iota
	NineSliceRound
	NineSliceRepeatTile
)

// FontKey identifies the resolved font for text measurement.
type FontKey struct {
	Family string
	Size   float32
	Weight int32
	Style  FontStyle
}

// GradientKind identifies a CSS gradient's geometry.
type GradientKind uint8

const (
	GradientLinear GradientKind = iota
	GradientRadial
)

// GradientShape is a radial gradient's ending shape.
type GradientShape uint8

const (
	GradientEllipse GradientShape = iota
	GradientCircle
)

// GradientSize selects the radial ending shape's extent.
type GradientSize uint8

const (
	GradientFarthestCorner GradientSize = iota
	GradientClosestSide
	GradientClosestCorner
	GradientFarthestSide
)

// GradientStop is one colour stop. Position is a fraction when Percent is true,
// and logical pixels otherwise. HasPosition is false for an automatically placed stop.
type GradientStop struct {
	Color       Color
	Position    float32
	Percent     bool
	HasPosition bool
}

// Gradient is a parsed gradient. Direction is used for to-side and to-corner
// linear gradients; Angle is radians clockwise from upward for angle gradients.
type Gradient struct {
	Key       string
	Kind      GradientKind
	Repeating bool
	Angle     float32
	Direction [2]float32
	Corner    bool
	Shape     GradientShape
	Size      GradientSize
	Position  [2]Length
	Stops     []GradientStop
}

// BackgroundLayer is one image in a background-image list. The first layer is on top.
type BackgroundLayer struct {
	Image    string
	Gradient *Gradient
	Repeat   BackgroundRepeat
	Size     [2]Length
	Position [2]Length
}

// Background is an element's resolved background.
type Background struct {
	Color      Color
	Layers     []BackgroundLayer
	LayerCount int
}

// BoxShadow is one parsed box shadow. Lengths are resolved during layout.
type BoxShadow struct {
	OffsetX      Length
	OffsetY      Length
	Blur         Length
	Spread       Length
	Color        Color
	CurrentColor bool
	Inset        bool
}

// ContentItem is one string or attr() in generated content.
type ContentItem struct {
	Text   string
	Attr   string
	IsAttr bool
}

// Insets is a set of four edge measurements in source-image pixels.
type Insets struct {
	Top, Right, Bottom, Left float32
}

// NineSlice is a resolved border image.
type NineSlice struct {
	Source string
	Slice  Insets
	Width  [boxSides]Length
	Outset [boxSides]Length
	Fill   bool
	Repeat NineSliceRepeat
}

// FlexStyle is an element's resolved flex configuration.
type FlexStyle struct {
	Direction FlexDirection
	Wrap      FlexWrap
	Grow      float32
	Shrink    float32
	Basis     Length
	Justify   JustifyContent
	Align     AlignItems
	AlignSelf AlignItems
	Gap       [2]Length
}

// FlexDirection is the main-axis direction.
type FlexDirection uint8

const (
	FlexRow FlexDirection = iota
	FlexRowReverse
	FlexColumn
	FlexColumnReverse
)

// FlexWrap controls flex line wrapping.
type FlexWrap uint8

const (
	FlexNoWrap FlexWrap = iota
	FlexWrapWrap
	FlexWrapReverse
)

// JustifyContent is main-axis distribution.
type JustifyContent uint8

const (
	JustifyStart JustifyContent = iota
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// AlignItems is cross-axis alignment.
type AlignItems uint8

const (
	AlignStretch AlignItems = iota
	AlignStart
	AlignCenter
	AlignEnd
	AlignAuto
)

// TrackRepeat is the repetition mode of a grid track.
type TrackRepeat uint8

const (
	RepeatNone TrackRepeat = iota
	RepeatCount
	RepeatAutoFill
	RepeatAutoFit
)

// Track is one grid track. Count is used only by RepeatCount.
type Track struct {
	Min, Max Length
	Repeat   TrackRepeat
	Count    int32
}

// GridStyle is an element's resolved grid configuration.
type GridStyle struct {
	Columns     []Track
	Rows        []Track
	Areas       []Value
	Area        []Value
	Row         []Value
	Column      []Value
	AutoRows    Length
	AutoColumns Length
	Gap         [2]Length
	// ColumnSpanAll is set by visible-row layout for its spacer boxes.
	ColumnSpanAll bool
}

// TimingKind identifies a CSS timing function.
type TimingKind uint8

const (
	TimingLinear TimingKind = iota
	TimingEase
	TimingEaseIn
	TimingEaseOut
	TimingEaseInOut
	TimingCubicBezier
	TimingSteps
)

// StepJump is the jump term of a steps() timing function.
type StepJump uint8

const (
	StepJumpEnd StepJump = iota
	StepJumpStart
	StepJumpNone
	StepJumpBoth
)

// TimingFunction is a resolved CSS timing function. Times are milliseconds.
type TimingFunction struct {
	Kind   TimingKind
	X1, Y1 float32
	X2, Y2 float32
	Steps  int32
	Jump   StepJump
}

// TransitionConfig is one resolved transition list item.
type TransitionConfig struct {
	Property string
	Duration float32
	Delay    float32
	Timing   TimingFunction
}

// AnimationDirection is an animation-direction keyword.
type AnimationDirection uint8

const (
	AnimationNormal AnimationDirection = iota
	AnimationReverse
	AnimationAlternate
	AnimationAlternateReverse
)

// AnimationFillMode is an animation-fill-mode keyword.
type AnimationFillMode uint8

const (
	AnimationFillNone AnimationFillMode = iota
	AnimationFillForwards
	AnimationFillBackwards
	AnimationFillBoth
)

// AnimationPlayState is an animation-play-state keyword.
type AnimationPlayState uint8

const (
	AnimationRunning AnimationPlayState = iota
	AnimationPaused
)

// MotionStyle holds transition and animation lists only for nodes that declare them.
type MotionStyle struct {
	Transitions []TransitionConfig
	Animations  []AnimationConfig
}

// AnimationConfig is one resolved animation list item.
type AnimationConfig struct {
	Name       string
	Duration   float32
	Delay      float32
	Timing     TimingFunction
	Iterations float32
	Direction  AnimationDirection
	Fill       AnimationFillMode
	PlayState  AnimationPlayState
}

// TextShadow is the single supported text shadow.
type TextShadow struct {
	OffsetX float32
	OffsetY float32
	Blur    float32
	Color   Color
}

// Computed is one node's resolved style; a flat struct, no maps.
type Computed struct {
	Display                 Display
	Position                Position
	Width, Height           Length
	MinW, MinH, MaxW, MaxH  Length
	Margin, Padding, Border [boxSides]Length
	BorderColor             Color
	BorderColors            [boxSides]Color
	BorderStyles            [boxSides]BorderStyle
	Radius                  float32
	OutlineWidth            Length
	OutlineOffset           Length
	OutlineColor            Color
	OutlineCurrentColor     bool
	OutlineStyle            BorderStyle
	Background              Background
	Shadows                 []BoxShadow
	Content                 []ContentItem
	contentSet              bool
	displaySet              bool
	BorderImage             NineSlice
	Opacity                 float32
	Color                   Color
	Font                    FontKey
	Flex                    FlexStyle
	Grid                    GridStyle
	Inset                   [boxSides]Length
	ZIndex                  int32
	Overflow                Overflow
	ScrollbarWidth          ScrollbarWidth
	ScrollbarColor          ScrollbarColors
	ScrollbarGutter         ScrollbarGutter
	ScrollBehavior          ScrollBehavior
	Contain                 Contain
	AspectRatio             float32
	LineHeight              Length
	TextAlign               TextAlign
	TextOverflow            TextOverflow
	WhiteSpace              WhiteSpace
	TextShadow              TextShadow
	CaretColor              Color
	AccentColor             Color
	ObjectFit               ObjectFit
	ObjectPosition          [2]Length
	ImageRendering          ImageRendering
	Translate               [2]Length
	Scale                   [2]float32
	Transform               []TransformFunction
	TransformOrigin         [2]Length
}

// ScopeID identifies one template or module instance. Zero is the module scope.
type ScopeID uint32

// SheetScope assigns a sheet to a template or module scope. A sheet absent from
// Scopes.Sheets is global and applies in every scope.
type SheetScope struct {
	Sheet *theme.Sheet
	Scope ScopeID
}

// Scopes describes the template and module scopes of the sheets being compiled.
// Sheets must already be in cascade order, with user.css last.
type Scopes struct {
	Sheets []SheetScope
}

// NodeInfo is the style-relevant part of one expanded markup node. Prev and Next
// link element siblings, so first-child and last-child need no child counts.
// State is used for ancestors; Resolve's state argument is used for n itself.
type NodeInfo struct {
	Tag           string
	Pseudo        string
	ID            string
	Classes       []string
	Attrs         []theme.Attr
	Parent        *NodeInfo
	FirstChild    *NodeInfo
	Prev, Next    *NodeInfo
	HasText       bool
	Scope         ScopeID
	State         State
	Root          bool
	WindowWidth   float32
	WindowHeight  float32
	RootFontSize  float32
	ReducedMotion bool
	// InlineScope identifies the node's inline custom-property declarations.
	InlineScope ScopeID
}

// RuleID identifies one compiled selector and its shared declaration range.
type RuleID int32
