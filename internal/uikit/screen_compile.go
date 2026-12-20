package uikit

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	maxTemplateDepth     = 16
	maxProblems          = 200
	maxRepeatRowsLaidOut = 512
	fragmentTag          = "#fragment"
	inlineScopePrefix    = "--asyncao-inline-"
	pseudoElementCount   = 2
)

// ScreenTemplate is an immutable expanded and binding-resolved screen.
type ScreenTemplate struct {
	pkg            *theme.Package
	bindings       *Bindings
	root           *screenNode
	sheet          *style.Sheet
	usedLists      []int
	externalImages bool
}

type screenNode struct {
	index        int32
	tag          string
	pseudo       string
	pos          theme.Pos
	attrs        []theme.Attr
	id           string
	classes      []string
	scope        style.ScopeID
	inlineScope  style.ScopeID
	children     []*screenNode
	text         valueExpression
	image        valueExpression
	imageBound   bool
	condition    compiledCondition
	hasCondition bool
	disabled     compiledCondition
	hasDisabled  bool
	dynamicClass []dynamicClass
	actions      []nodeAction
	repeat       *repeatSpec
	element      *elementNodeSpec
	inlineVars   []inlineVar
	boundAttrs   []boundAttr
	paragraph    bool
}

type boundAttr struct {
	index      int
	expression valueExpression
}

type dynamicClass struct {
	name      string
	attr      int
	condition compiledCondition
}

type repeatSpec struct {
	list  int
	alias string
	row   uint32
}

type elementNodeSpec struct {
	binding int
	spec    GoElementSpec
	attrs   []valueExpression
}

type inlineVar struct {
	name       string
	expression valueExpression
}

type templateParam struct {
	name         string
	defaultValue string
	required     bool
}

type templateDef struct {
	node   *theme.Node
	params []templateParam
}

type screenCompiler struct {
	pkg          *theme.Package
	bindings     *Bindings
	problems     []theme.Problem
	sheets       []*theme.Sheet
	scopes       []style.SheetScope
	templates    map[string]templateDef
	scopesByNode map[*theme.Node]style.ScopeID
	inlineByNode map[*theme.Node]style.ScopeID
	nextScope    style.ScopeID
	nextRow      uint32
	nextNode     int32
	usedLists    map[int]bool
}

func newScreenCompiler(pkg *theme.Package, bindings *Bindings) *screenCompiler {
	if bindings == nil {
		bindings = &Bindings{byName: map[string]int{}}
	}
	return &screenCompiler{
		pkg: pkg, bindings: bindings, templates: make(map[string]templateDef),
		scopesByNode: make(map[*theme.Node]style.ScopeID), inlineByNode: make(map[*theme.Node]style.ScopeID),
		nextScope: 1, nextRow: 1, usedLists: make(map[int]bool),
	}
}

// CompileScreen expands modules and templates, resolves bindings and compiles one screen on the theme worker.
func CompileScreen(pkg *theme.Package, name string, bindings *Bindings) (*ScreenTemplate, []theme.Problem) {
	compiler := newScreenCompiler(pkg, bindings)
	if pkg == nil {
		compiler.error(theme.Pos{}, "nil theme package")
		return &ScreenTemplate{}, compiler.problems
	}
	if pkg.Layout == nil {
		compiler.error(theme.Pos{}, "nil theme layout")
		return &ScreenTemplate{}, compiler.problems
	}
	compiler.collectTemplates(pkg.Layout)
	for _, module := range pkg.Modules {
		compiler.collectTemplates(module)
	}
	compiler.sheets = append(compiler.sheets, pkg.Sheets...)
	compiler.collectGlobalStyles(findFirstTag(pkg.Layout, "head"))
	screen := compiler.findScreen(pkg.Layout, name)
	if screen == nil {
		compiler.error(pkg.Layout.Pos, "screen not found: "+name)
		return &ScreenTemplate{}, compiler.problems
	}
	compiler.collectGlobalStyles(screen)
	expanded := compiler.expandNode(screen, nil, nil, 0, 0, make(map[string]bool))
	template := &ScreenTemplate{pkg: pkg, bindings: bindings}
	if expanded != nil {
		template.root = compiler.compileNode(expanded, nil)
	}
	for list := range compiler.usedLists {
		template.usedLists = append(template.usedLists, list)
	}
	sheet, styleProblems := style.Compile(compiler.sheets, style.Scopes{Sheets: compiler.scopes})
	template.sheet = sheet
	compiler.addProblems(styleProblems)
	if sheet.HasPseudoElements() {
		compiler.addPseudoElements(template.root)
	}
	return template, compiler.problems
}

// CompileFragment compiles one self-contained document root, such as a chatbox skin or an effect.
func CompileFragment(pkg *theme.Package, root *theme.Node, sheets []*theme.Sheet, bindings *Bindings) (*ScreenTemplate, []theme.Problem) {
	compiler := newScreenCompiler(pkg, bindings)
	if root == nil {
		compiler.error(theme.Pos{}, "nil document root")
		return &ScreenTemplate{}, compiler.problems
	}
	compiler.sheets = append(compiler.sheets, sheets...)
	compiler.collectGlobalStyles(root)
	expanded := compiler.expandNode(root, nil, nil, 0, 0, make(map[string]bool))
	template := &ScreenTemplate{pkg: pkg, bindings: compiler.bindings, externalImages: true}
	if expanded != nil {
		template.root = compiler.compileNode(expanded, nil)
	}
	sheet, styleProblems := style.Compile(compiler.sheets, style.Scopes{Sheets: compiler.scopes})
	template.sheet = sheet
	compiler.addProblems(styleProblems)
	if sheet.HasPseudoElements() {
		compiler.addPseudoElements(template.root)
	}
	return template, compiler.problems
}

func (c *screenCompiler) addPseudoElements(node *screenNode) {
	if node == nil || node.pseudo != "" {
		return
	}
	original := node.children
	if node.tag != "" && node.tag != fragmentTag {
		before := c.newPseudoNode(node, "before")
		after := c.newPseudoNode(node, "after")
		node.children = make([]*screenNode, 0, len(original)+pseudoElementCount)
		if before != nil {
			node.children = append(node.children, before)
		}
		node.children = append(node.children, original...)
		if after != nil {
			node.children = append(node.children, after)
		}
	}
	for _, child := range original {
		c.addPseudoElements(child)
	}
	node.paragraph = paragraphNode(node)
}

func (c *screenCompiler) newPseudoNode(origin *screenNode, pseudo string) *screenNode {
	if c.nextNode >= maxNodes {
		c.error(origin.pos, "screen with pseudo-elements exceeds maxNodes")
		return nil
	}
	node := &screenNode{
		index: c.nextNode, tag: origin.tag, pseudo: pseudo, pos: origin.pos,
		id: origin.id, classes: origin.classes, scope: origin.scope, inlineScope: origin.inlineScope,
		attrs: append([]theme.Attr(nil), origin.attrs...),
	}
	c.nextNode++
	return node
}

func (c *screenCompiler) error(pos theme.Pos, message string) {
	if len(c.problems) >= maxProblems {
		return
	}
	c.problems = append(c.problems, theme.Problem{Pos: pos, Msg: message, Kind: theme.ProblemError})
}

func (c *screenCompiler) addProblems(problems []theme.Problem) {
	for _, problem := range problems {
		if len(c.problems) >= maxProblems {
			return
		}
		c.problems = append(c.problems, problem)
	}
}

func (c *screenCompiler) findScreen(node *theme.Node, name string) *theme.Node {
	if node == nil {
		return nil
	}
	if node.Tag == "screen" && attribute(node, "name") == name {
		return node
	}
	for _, child := range node.Kids {
		if found := c.findScreen(child, name); found != nil {
			return found
		}
	}
	return nil
}

func findFirstTag(node *theme.Node, tag string) *theme.Node {
	if node == nil {
		return nil
	}
	if node.Tag == tag {
		return node
	}
	for _, child := range node.Kids {
		if found := findFirstTag(child, tag); found != nil {
			return found
		}
	}
	return nil
}

func attribute(node *theme.Node, name string) string {
	value, _ := attributeValue(node, name)
	return value
}

func attributeValue(node *theme.Node, name string) (string, bool) {
	for _, attr := range node.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}
	return "", false
}

func (c *screenCompiler) collectTemplates(node *theme.Node) {
	if node == nil {
		return
	}
	if node.Tag == "template" {
		name := attribute(node, "name")
		if name == "" {
			c.error(node.Pos, "template has no name")
			return
		}
		if _, exists := c.templates[name]; exists {
			c.error(node.Pos, "duplicate template "+name)
			return
		}
		c.templates[name] = templateDef{node: node, params: parseTemplateParams(attribute(node, "params"))}
	}
	for _, child := range node.Kids {
		c.collectTemplates(child)
	}
}

func parseTemplateParams(source string) []templateParam {
	var params []templateParam
	for _, field := range splitTemplateParams(source) {
		name, defaultValue, hasDefault := strings.Cut(field, "=")
		params = append(params, templateParam{name: name, defaultValue: defaultValue, required: !hasDefault})
	}
	return params
}

func splitTemplateParams(source string) []string {
	var fields []string
	start, depth := -1, 0
	var quote byte
	for index := 0; index <= len(source); index++ {
		if index == len(source) || quote == 0 && depth == 0 && isParamSpace(source[index]) {
			if start >= 0 {
				fields = append(fields, source[start:index])
				start = -1
			}
			if index == len(source) {
				break
			}
			continue
		}
		if start < 0 {
			start = index
		}
		char := source[index]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		switch char {
		case '(', '{':
			depth++
		case ')', '}':
			depth--
		}
	}
	return fields
}

func isParamSpace(char byte) bool {
	switch char {
	case ' ', '\t', '\r', '\n':
		return true
	default:
		return false
	}
}

func (c *screenCompiler) collectGlobalStyles(node *theme.Node) {
	if node == nil {
		return
	}
	if node.Tag == "style" {
		c.addStyle(node, 0, false)
		return
	}
	for _, child := range node.Kids {
		if child.Tag == "template" || child.Tag == "module" {
			continue
		}
		c.collectGlobalStyles(child)
	}
}

func (c *screenCompiler) addStyle(node *theme.Node, scope style.ScopeID, scoped bool) {
	sheet, problems := theme.ReadCSS(node.Pos.File, []byte(textContent(node)))
	for _, problem := range problems {
		problem.Pos = node.Pos
		c.addProblems([]theme.Problem{problem})
	}
	c.sheets = append(c.sheets, sheet)
	if scoped {
		c.scopes = append(c.scopes, style.SheetScope{Sheet: sheet, Scope: scope})
	}
}

func textContent(node *theme.Node) string {
	if node.Tag == "" {
		return node.Text
	}
	var text strings.Builder
	for _, child := range node.Kids {
		text.WriteString(textContent(child))
	}
	return text.String()
}

func (c *screenCompiler) expandNode(source *theme.Node, params map[string]string, slots []*theme.Node, scope style.ScopeID, depth int, stack map[string]bool) *theme.Node {
	if source == nil {
		return nil
	}
	if source.Tag == "" {
		clone := *source
		clone.Text = substituteParams(source.Text, params)
		return &clone
	}
	switch source.Tag {
	case "template", "style":
		return nil
	case "slot":
		return &theme.Node{Tag: fragmentTag, Pos: source.Pos, Kids: slots}
	case "module":
		return c.expandModule(source, depth, stack)
	}
	if definition, ok := c.templates[source.Tag]; ok {
		return c.expandTemplate(source, definition, params, scope, depth, stack)
	}
	clone := &theme.Node{Tag: source.Tag, Text: substituteParams(source.Text, params), Pos: source.Pos}
	c.scopesByNode[clone] = scope
	for _, attr := range source.Attrs {
		clone.Attrs = append(clone.Attrs, theme.Attr{Name: attr.Name, Value: substituteParams(attr.Value, params), Pos: attr.Pos})
	}
	for _, child := range source.Kids {
		expanded := c.expandNode(child, params, slots, scope, depth, stack)
		appendExpanded(clone, expanded)
	}
	return clone
}

func appendExpanded(parent, child *theme.Node) {
	if child == nil {
		return
	}
	if child.Tag != fragmentTag {
		parent.Kids = append(parent.Kids, child)
		return
	}
	parent.Kids = append(parent.Kids, child.Kids...)
}

func (c *screenCompiler) expandModule(source *theme.Node, depth int, stack map[string]bool) *theme.Node {
	name := attribute(source, "src")
	module := c.pkg.Modules[name]
	if module == nil {
		c.error(source.Pos, "module not found: "+name)
		return nil
	}
	if depth >= maxTemplateDepth || stack["module:"+name] {
		c.error(source.Pos, "module instantiation exceeds maxTemplateDepth or is cyclic: "+name)
		return nil
	}
	stack["module:"+name] = true
	defer delete(stack, "module:"+name)
	scope := c.newScope()
	fragment := &theme.Node{Tag: fragmentTag, Pos: source.Pos}
	for _, child := range module.Kids {
		if child.Tag == "style" {
			c.addStyle(child, scope, true)
			continue
		}
		expanded := c.expandNode(child, nil, nil, scope, depth+1, stack)
		appendExpanded(fragment, expanded)
	}
	return fragment
}

func (c *screenCompiler) expandTemplate(source *theme.Node, definition templateDef, callerParams map[string]string, callerScope style.ScopeID, depth int, stack map[string]bool) *theme.Node {
	name := source.Tag
	if depth >= maxTemplateDepth || stack["template:"+name] {
		c.error(source.Pos, "template instantiation exceeds maxTemplateDepth or is cyclic: "+name)
		return nil
	}
	values := make(map[string]string, len(definition.params))
	for _, param := range definition.params {
		value := param.defaultValue
		if raw, present := attributeValue(source, param.name); present {
			value = raw
		} else if param.required {
			c.error(source.Pos, "template "+name+" is missing param "+param.name)
		}
		values[param.name] = substituteParams(value, callerParams)
	}
	for _, attr := range source.Attrs {
		if _, declared := values[attr.Name]; declared || commonTemplateAttr(attr.Name) {
			continue
		}
		c.error(attr.Pos, "unknown template param "+attr.Name+" on "+name)
	}
	slots := make([]*theme.Node, 0, len(source.Kids))
	for _, child := range source.Kids {
		expanded := c.expandNode(child, callerParams, nil, callerScope, depth, stack)
		if expanded != nil {
			slots = append(slots, expanded)
		}
	}
	stack["template:"+name] = true
	defer delete(stack, "template:"+name)
	scope := c.newScope()
	fragment := &theme.Node{Tag: fragmentTag, Pos: source.Pos}
	for _, child := range definition.node.Kids {
		if child.Tag == "style" {
			c.addStyle(child, scope, true)
			continue
		}
		expanded := c.expandNode(child, values, slots, scope, depth+1, stack)
		appendExpanded(fragment, expanded)
	}
	if first := firstExpandedElement(fragment); first != nil {
		for _, attr := range source.Attrs {
			if commonTemplateAttr(attr.Name) {
				first.Attrs = append(first.Attrs, theme.Attr{Name: attr.Name, Value: substituteParams(attr.Value, callerParams), Pos: attr.Pos})
			}
		}
	}
	return fragment
}

func firstExpandedElement(node *theme.Node) *theme.Node {
	if node == nil {
		return nil
	}
	if node.Tag != fragmentTag {
		return node
	}
	for _, child := range node.Kids {
		if found := firstExpandedElement(child); found != nil {
			return found
		}
	}
	return nil
}

func commonTemplateAttr(name string) bool {
	switch name {
	case "id", "class", "style", "if", "disabled", "title", "on-click", "on-right-click", "on-submit", "on-wheel":
		return true
	default:
		return strings.HasPrefix(name, "class.")
	}
}

func (c *screenCompiler) newScope() style.ScopeID {
	scope := c.nextScope
	c.nextScope++
	return scope
}

func substituteParams(text string, params map[string]string) string {
	if len(params) == 0 {
		return text
	}
	var out strings.Builder
	for index := 0; index < len(text); {
		if index+1 < len(text) && (text[index:index+2] == "{{" || text[index:index+2] == "}}") {
			out.WriteString(text[index : index+2])
			index += 2
			continue
		}
		if text[index] != '{' {
			out.WriteByte(text[index])
			index++
			continue
		}
		end := strings.IndexByte(text[index+1:], '}')
		if end < 0 {
			out.WriteString(text[index:])
			break
		}
		end += index + 1
		name := text[index+1 : end]
		if value, ok := params[name]; ok {
			out.WriteString(value)
		} else {
			out.WriteString(text[index : end+1])
		}
		index = end + 1
	}
	return out.String()
}

func (c *screenCompiler) compileNode(source *theme.Node, scope *compileScope) *screenNode {
	if source == nil {
		return nil
	}
	if source.Tag == fragmentTag {
		node := &screenNode{tag: fragmentTag, pos: source.Pos, index: noExpressionNode}
		for _, child := range source.Kids {
			if compiled := c.compileNode(child, scope); compiled != nil {
				node.children = append(node.children, compiled)
			}
		}
		return node
	}
	if c.nextNode >= maxNodes {
		c.error(source.Pos, "screen exceeds maxNodes")
		return nil
	}
	node := &screenNode{index: c.nextNode, tag: source.Tag, pos: source.Pos, scope: c.scopesByNode[source], inlineScope: c.inlineByNode[source]}
	c.nextNode++
	if source.Tag == "" {
		node.text = c.compileValueExpression(source.Text, scope, source.Pos)
		return node
	}
	node.attrs = append(node.attrs, source.Attrs...)
	for _, attr := range source.Attrs {
		switch attr.Name {
		case "id":
			node.id = attr.Value
		case "class":
			node.classes = strings.Fields(attr.Value)
		}
	}
	var element *elementNodeSpec
	if bindingIndex, ok := c.bindings.byName[source.Tag]; ok && c.bindings.list[bindingIndex].kind == bindingElement {
		spec := c.bindings.list[bindingIndex].element
		element = &elementNodeSpec{binding: bindingIndex, spec: spec, attrs: make([]valueExpression, len(spec.Attrs))}
		node.element = element
	} else if !knownScreenTag(source.Tag) {
		c.error(source.Pos, "unknown element <"+source.Tag+">")
	} else if goDrawnScreenTag(source.Tag) {
		c.error(source.Pos, "no Go-drawn element spec registered for <"+source.Tag+">")
	}
	for attrIndex, attr := range source.Attrs {
		switch {
		case attr.Name == "if":
			node.condition = c.compileCondition(attr.Value, scope, attr.Pos)
			node.hasCondition = true
		case attr.Name == "disabled":
			node.disabled = c.compileCondition(attr.Value, scope, attr.Pos)
			node.hasDisabled = true
		case strings.HasPrefix(attr.Name, "class."):
			node.dynamicClass = append(node.dynamicClass, dynamicClass{name: strings.TrimPrefix(attr.Name, "class."), attr: attrIndex,
				condition: c.compileCondition(attr.Value, scope, attr.Pos)})
		case attr.Name == "style":
			vars, inlineScope := c.compileInlineStyle(node, attr, element, scope)
			node.inlineVars = append(node.inlineVars, vars...)
			node.inlineScope = inlineScope
		case strings.HasPrefix(attr.Name, "on-"):
			event := strings.TrimPrefix(attr.Name, "on-")
			if !c.validEvent(event, element) {
				c.error(attr.Pos, "event is not declared for <"+source.Tag+">: "+event)
				continue
			}
			if action := c.compileAction(attr.Value, scope, attr.Pos); action != nil {
				node.actions = append(node.actions, nodeAction{event: event, action: action})
			}
		case attr.Name == "src" && source.Tag == "img":
			node.image = c.compileValueExpression(attr.Value, scope, attr.Pos)
			node.imageBound = expressionHasBinding(node.image)
			node.boundAttrs = append(node.boundAttrs, boundAttr{index: attrIndex, expression: node.image})
		case attr.Name == "model" && source.Tag == "repeat":
			// The repeat model is resolved below, after its alias is known.
		case attr.Name == "as" && source.Tag == "repeat":
			// The repeat alias scopes only the repeat body.
		case attr.Name == "bind":
			_ = c.compileValueExpression("{"+attr.Value+"}", scope, attr.Pos)
		default:
			if element != nil && !commonElementAttr(attr.Name) && !elementHasAttr(element.spec, attr.Name) {
				c.error(attr.Pos, "unknown attribute "+attr.Name+" on <"+source.Tag+">")
				continue
			}
			if strings.Contains(attr.Value, "{") {
				expression := c.compileValueExpression(attr.Value, scope, attr.Pos)
				node.boundAttrs = append(node.boundAttrs, boundAttr{index: attrIndex, expression: expression})
			}
		}
	}
	if source.Tag == "repeat" {
		node.repeat = c.compileRepeat(source, node)
		scope = &compileScope{parent: scope, alias: attribute(source, "as"), row: node.repeat.row, list: node.repeat.list}
	}
	if element != nil {
		c.compileElementAttrs(source, element, scope)
	}
	for _, child := range source.Kids {
		if compiled := c.compileNode(child, scope); compiled != nil {
			node.children = append(node.children, compiled)
		}
	}
	node.paragraph = paragraphNode(node)
	return node
}

func (c *screenCompiler) compileRepeat(source *theme.Node, node *screenNode) *repeatSpec {
	model := attribute(source, "model")
	alias := attribute(source, "as")
	index, ok := c.bindings.byName[model]
	if !ok || c.bindings.list[index].kind != bindingList {
		c.error(source.Pos, "unknown repeat model "+model)
		index = 0
	} else {
		c.usedLists[index] = true
	}
	if alias == "" {
		c.error(source.Pos, "repeat has no as alias")
	}
	row := c.nextRow
	c.nextRow++
	return &repeatSpec{list: index, alias: alias, row: row}
}

func (c *screenCompiler) compileElementAttrs(source *theme.Node, element *elementNodeSpec, scope *compileScope) {
	for index, spec := range element.spec.Attrs {
		raw, present := attributeValue(source, spec.Name)
		if !present && spec.Required {
			c.error(source.Pos, "element <"+source.Tag+"> is missing attribute "+spec.Name)
			continue
		}
		element.attrs[index] = c.compileValueExpression(raw, scope, source.Pos)
		if present && raw != "" && !strings.Contains(raw, "{") {
			literal := literalValue(raw)
			if spec.Kind != ValueInvalid && literal.Kind != spec.Kind && !(spec.Kind == ValueAsset && literal.Kind == ValueText) {
				c.error(source.Pos, "wrong value kind for attribute "+spec.Name)
			}
			if len(spec.Allowed) > 0 && !slicesContains(spec.Allowed, raw) {
				c.error(source.Pos, "invalid value "+raw+" for attribute "+spec.Name)
			}
		}
	}
}

func slicesContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func elementHasAttr(spec GoElementSpec, name string) bool {
	for _, attr := range spec.Attrs {
		if attr.Name == name {
			return true
		}
	}
	return false
}

func commonElementAttr(name string) bool {
	switch name {
	case "id", "class", "style", "if", "disabled", "title", "bind":
		return true
	default:
		return strings.HasPrefix(name, "class.") || strings.HasPrefix(name, "on-")
	}
}

func (c *screenCompiler) validEvent(event string, element *elementNodeSpec) bool {
	if element != nil {
		return slicesContains(element.spec.Events, event)
	}
	switch event {
	case "click", "right-click", "submit", "wheel", "name-click":
		return true
	default:
		return false
	}
}

func goDrawnScreenTag(tag string) bool {
	switch tag {
	case "viewport", "chat-log", "mascot":
		return true
	default:
		return false
	}
}

func knownScreenTag(tag string) bool {
	switch tag {
	case "html", "head", "body", "screen", "module", "template", "slot", "repeat", "tabs", "tab", "dialog",
		"div", "span", "img", "button", "option", "link", "meta", "title", "style", "input", "textarea", "select",
		"viewport", "chat-log", "mascot", "chatbox", "showname", "message", "arrow", "char-icon", "evidence",
		"shout", "speedlines", "br", "col", "area", "hr", "source", "wbr":
		return true
	default:
		return false
	}
}

func expressionHasBinding(expression valueExpression) bool {
	for _, part := range expression.parts {
		if part.binding {
			return true
		}
	}
	return false
}

func paragraphNode(node *screenNode) bool {
	if node.tag == "" {
		return true
	}
	for _, child := range node.children {
		if child.pseudo != "" {
			continue
		}
		if child.tag != "" && child.tag != "span" && child.tag != fragmentTag {
			return false
		}
		if child.tag == "span" && !paragraphNode(child) {
			return false
		}
	}
	return len(node.children) > 0
}
