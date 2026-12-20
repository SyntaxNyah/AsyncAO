package scene

// SceneEffect is one effect trigger. Gen changes for every trigger, including inline and frame realization.
type SceneEffect struct {
	Name        string
	Origin      string
	Folder      string
	WireSound   string
	CharName    string
	Realization bool
	Visible     bool
	Gen         uint64
}
