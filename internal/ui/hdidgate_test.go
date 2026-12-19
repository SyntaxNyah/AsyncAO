package ui

// The wiring gate for the per-server HDID.
//
// WHY SOURCE AND NOT BEHAVIOUR: the
// property is "the id we hand a session is the one derived for the server that
// session is connecting to". A behavioural test can only see the id a session got,
// and every wrong answer is a well-shaped id too — a constant, a cached one from
// the previous tab, the same value for both tabs. What makes it right is that the
// derivation reads the address being dialled, at the call, and that is placement.
//
// These are deletion-catchers, not mirrors: they contain no copy of the hashing
// and would go red if the funnel were bypassed, not if it changed shape.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

var (
	sourcesOnce sync.Once
	sourceFiles map[string]*ast.File
	sourcesErr  error
)

// parseNonTestSources parses every non-test .go file in this package once per run.
// An empty result is a failure: a gate that read nothing passes everything.
func parseNonTestSources(t *testing.T) map[string]*ast.File {
	t.Helper()
	sourcesOnce.Do(func() {
		entries, err := os.ReadDir(".")
		if err != nil {
			sourcesErr = err
			return
		}
		fset := token.NewFileSet()
		sourceFiles = map[string]*ast.File{}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				sourcesErr = err
				return
			}
			sourceFiles[name] = f
		}
	})
	if sourcesErr != nil {
		t.Fatalf("parse this package: %v", sourcesErr)
	}
	if len(sourceFiles) == 0 {
		t.Fatal("no production sources found: the gate would pass vacuously")
	}
	return sourceFiles
}

// packageFuncs visits every function and method with a body, in file-name order.
func packageFuncs(t *testing.T, visit func(file, fn string, body *ast.BlockStmt)) {
	t.Helper()
	files := parseNonTestSources(t)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for _, d := range files[name].Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				visit(name, fd.Name.Name, fd.Body)
			}
		}
	}
}

// callsNamed returns every call inside n whose function name is fn, in source order.
func callsNamed(n ast.Node, fn string) []*ast.CallExpr {
	var out []*ast.CallExpr
	ast.Inspect(n, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && callName(call) == fn {
			out = append(out, call)
		}
		return true
	})
	return out
}

// callName is the selector's last segment for x.F(), the identifier for F(), "" otherwise.
func callName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fn.Sel.Name
	case *ast.Ident:
		return fn.Name
	}
	return ""
}

// mentionsIdent reports whether e reads the identifier name anywhere inside it.
func mentionsIdent(e ast.Expr, name string) bool {
	found := false
	ast.Inspect(e, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// hdidFuncDecl returns the declaration (not just the body) of the named function, so
// a gate can read its PARAMETER names as well as its statements. The file argument is
// a HINT, not a lock: the declaration is resolved package-wide, so a file split that
// moves the function keeps the gate green.
func hdidFuncDecl(t *testing.T, file, fn string) *ast.FuncDecl {
	t.Helper()
	files := parseNonTestSources(t)
	check := func(f *ast.File) *ast.FuncDecl {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == fn && fd.Body != nil {
				return fd
			}
		}
		return nil
	}
	if f, ok := files[file]; ok {
		if fd := check(f); fd != nil {
			return fd
		}
	}
	for name, f := range files {
		if name == file {
			continue
		}
		if fd := check(f); fd != nil {
			return fd
		}
	}
	t.Fatalf("no function %s — it was renamed or removed, and its wiring gate now checks nothing", fn)
	return nil
}

// firstParamName is the name of a function's first parameter.
func firstParamName(t *testing.T, fd *ast.FuncDecl) string {
	t.Helper()
	if fd.Type.Params.NumFields() == 0 || len(fd.Type.Params.List[0].Names) == 0 {
		t.Fatalf("%s takes no named first parameter", fd.Name.Name)
	}
	return fd.Type.Params.List[0].Names[0].Name
}

// identAssignedToField returns the plain identifier assigned to `<x>.field`
// inside n, or "" when the field is never assigned one. It lets a gate learn what
// the code CALLS the value it treats as a given server's identity, instead of
// hard-coding a variable name.
func identAssignedToField(n ast.Node, field string) string {
	name := ""
	ast.Inspect(n, func(node ast.Node) bool {
		as, ok := node.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		sel, ok := as.Lhs[0].(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != field {
			return true
		}
		if id, ok := as.Rhs[0].(*ast.Ident); ok {
			name = id.Name
		}
		return name == ""
	})
	return name
}

// The session that talks to a server must be built with the id derived FOR that
// server's address — the same address the rest of the per-server state is keyed
// by (a.activeState().serverKey). Deriving it from anything else (a bare hdid(), a package
// variable, a remembered value) fails here, and so does a tab whose id comes from
// a different server than its preferences do.
func TestTheSessionGetsTheIDForTheServerItDials(t *testing.T) {
	fd := hdidFuncDecl(t, "", "connectWith")
	url := identAssignedToField(fd.Body, "serverKey")
	if url == "" {
		t.Fatal("connectWith no longer assigns a plain identifier to serverKey — the gate cannot tell which value names this server")
	}
	calls := callsNamed(fd.Body, "NewSession")
	if len(calls) != 1 {
		t.Fatalf("connectWith makes %d NewSession calls, want 1 — the gate below checks only what it can see", len(calls))
	}
	args := calls[0].Args
	if len(args) == 0 {
		t.Fatal("NewSession is called with no arguments")
	}
	last := args[len(args)-1]
	call, ok := last.(*ast.CallExpr)
	if !ok || callName(call) != "hdid" {
		t.Fatalf("NewSession's id argument is not an hdid(...) call — a session must never carry an id from anywhere else")
	}
	if len(call.Args) == 0 {
		t.Fatal("hdid is called with no server address: the id would be the same on every server, which is the replay hole the per-server scheme closes")
	}
	if !mentionsIdent(call.Args[0], url) {
		t.Errorf("hdid's argument does not mention %s — the id must be derived from the address being dialled, not from remembered state", url)
	}
}

// One funnel: hdid is the only place in this package that asks internal/hwid for
// an id, and it passes its own parameter through. A second call site could ask
// with a different address (or a constant) and put a mismatched id on the wire.
func TestOnlyHdidAsksForAnID(t *testing.T) {
	seen := false
	packageFuncs(t, func(file, fn string, body *ast.BlockStmt) {
		calls := callsNamed(body, "For")
		if len(calls) == 0 {
			return
		}
		if fn != "hdid" {
			t.Errorf("%s: %s calls hwid.For — every id goes through hdid, so all of them are derived the same way", file, fn)
			return
		}
		seen = true
		fd := hdidFuncDecl(t, file, fn)
		param := firstParamName(t, fd)
		for _, c := range calls {
			if len(c.Args) == 0 || !mentionsIdent(c.Args[0], param) {
				t.Errorf("%s: hdid does not pass its %s parameter to hwid.For", file, param)
			}
		}
	})
	if !seen {
		t.Error("no function calls hwid.For: the client would be sending an id it did not derive, or none at all")
	}
}
