package scene

// TextEffectSpan tags Len runes from Start, an index into the clean text (after zero-width and \cN strips).
type TextEffectSpan struct {
	Start  int
	Len    int
	Effect uint8
}
