package uikit

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

// Relative selectors read child state before the normal top-down resolve reaches
// those children, so their inputs are refreshed in a prepass.
func (s *ScreenInstance) prepareRelativeSelectors(c *Ctx) {
	for _, node := range s.nodes {
		previousState := node.info.State
		s.updateNodeState(node, c)
		if node.info.State != previousState {
			s.motionGeneration++
		}
		s.updateDynamicClasses(node)
		s.updateNodeValues(node)
	}
	for _, node := range s.nodes {
		node.info.HasText = s.nodeHasText(node)
	}
}

func (s *ScreenInstance) nodeHasText(node *instanceNode) bool {
	if node.text != "" {
		return true
	}
	for _, child := range node.children {
		if child.template.tag == "" && child.text != "" {
			return true
		}
	}
	return false
}

func (s *ScreenInstance) syncReducedMotion(c *Ctx) {
	reduced := c != nil && c.ReducedMotion
	changed := false
	for _, node := range s.nodes {
		if node.info.ReducedMotion == reduced {
			continue
		}
		node.info.ReducedMotion = reduced
		node.candidatesValid = false
		node.dirty = true
		changed = true
	}
	if changed {
		s.paintNeeded = true
	}
}

func (s *ScreenInstance) updateNodeState(node *instanceNode, c *Ctx) {
	template := node.template
	node.info.State = node.state
	if template.pseudo != "" && node.parent != nil {
		node.info.State = node.parent.info.State
	}
	if c != nil && c.Focus != nil && c.Focus.ID() == node.capture {
		node.info.State |= style.StateFocus
	}
	if template.hasDisabled && s.evalCondition(template.disabled, template.disabled.root, node) {
		node.info.State |= style.StateDisabled
	}
}

func (s *ScreenInstance) updateDynamicClasses(node *instanceNode) {
	for _, class := range node.template.dynamicClass {
		value := falseClassValue
		if s.evalCondition(class.condition, class.condition.root, node) {
			value = trueClassValue
		}
		if node.info.Attrs[class.attr].Value != value {
			node.info.Attrs[class.attr].Value = value
			node.candidatesValid = false
			s.markStructureAncestorsDirty(node)
		}
	}
}
