package uikit

import (
	"slices"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// DocumentVariable is one external custom property on a document root.
type DocumentVariable struct {
	Name   string
	Values []style.Value
}

// SetRootState changes the viewport-owned attributes and classes on a document root.
func (s *ScreenInstance) SetRootState(attrs []theme.Attr, classes []string) {
	if s == nil {
		return
	}
	if s.root == nil {
		s.pendingAttrs = slices.Clone(attrs)
		s.pendingClasses = slices.Clone(classes)
		return
	}
	if slices.Equal(s.root.info.Attrs, attrs) && slices.Equal(s.root.info.Classes, classes) {
		return
	}
	s.root.info.Attrs = slices.Clone(attrs)
	s.root.info.Classes = slices.Clone(classes)
	s.invalidateDocumentRoot()
}

// SetRootVariables changes external custom properties on a document root.
func (s *ScreenInstance) SetRootVariables(variables []DocumentVariable) {
	if s == nil {
		return
	}
	if s.root == nil {
		s.pendingVariables = slices.Clone(variables)
		return
	}
	changed := false
	for _, variable := range variables {
		if s.root.vars.SetResolved(variable.Name, variable.Values) {
			changed = true
		}
	}
	if changed {
		s.invalidateDocumentRoot()
	}
}

// RootRect returns the document root's current device rectangle.
func (s *ScreenInstance) RootRect() (sdl.Rect, bool) {
	if s == nil || s.root == nil || s.root.box < 0 {
		return sdl.Rect{}, false
	}
	return s.nodeRect(s.root), true
}

// RootZIndex returns the document root's computed stacking value.
func (s *ScreenInstance) RootZIndex() int32 {
	if s == nil || s.root == nil {
		return 0
	}
	return s.root.computed.ZIndex
}

func (s *ScreenInstance) applyPendingDocument() {
	if s.root == nil || s.pendingAttrs == nil && s.pendingClasses == nil && s.pendingVariables == nil {
		return
	}
	if s.pendingAttrs != nil || s.pendingClasses != nil {
		s.root.info.Attrs = s.pendingAttrs
		s.root.info.Classes = s.pendingClasses
		s.pendingAttrs, s.pendingClasses = nil, nil
	}
	for _, variable := range s.pendingVariables {
		s.root.vars.SetResolved(variable.Name, variable.Values)
	}
	s.pendingVariables = nil
	s.invalidateDocumentRoot()
}

func (s *ScreenInstance) invalidateDocumentRoot() {
	for _, node := range s.nodes {
		node.candidatesValid = false
	}
	s.motionGeneration++
	s.paintNeeded = true
	s.markDirty(s.root)
}
