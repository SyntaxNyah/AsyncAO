package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"strings"

	"golang.org/x/tools/go/packages"
)

// analyse loads every package in the module and returns the exported internal/ functions and methods with no use
// in any non-test file.
func analyse(root string) ([]finding, error) {
	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
		Dir:   root,
		Tests: false,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, err
	}
	if packages.PrintErrors(pkgs) > 0 {
		return nil, fmt.Errorf("packages failed to load")
	}

	// Every object referenced from production code, across the whole module.
	used := map[types.Object]bool{}
	// Interfaces a concrete method may be called through (std plus the module's own): Uses records such a call
	// against the interface's method object, not the concrete one, so a receiver that implements the interface with
	// that method is not reported. The receiver must really implement the interface.
	var ifaces []*types.Interface
	ifaces = append(ifaces, stdInterfaces(pkgs)...)
	for _, p := range pkgs {
		for _, obj := range p.TypesInfo.Uses {
			used[obj] = true
			// A method of an instantiated generic type is a distinct object; credit the generic declaration.
			if fn, ok := obj.(*types.Func); ok {
				used[fn.Origin()] = true
			}
		}
		for _, obj := range p.TypesInfo.Defs {
			tn, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			if it, ok := tn.Type().Underlying().(*types.Interface); ok {
				ifaces = append(ifaces, it)
			}
		}
	}

	var out []finding
	for _, p := range pkgs {
		// Test-support packages (…/xtest) exist for _test.go files, which this check does not count.
		if !strings.HasPrefix(p.PkgPath, internalPath) || strings.HasSuffix(p.PkgPath, "test") {
			continue
		}
		short := strings.TrimPrefix(p.PkgPath, modulePath+"/")
		for i, file := range p.Syntax {
			if strings.HasSuffix(p.CompiledGoFiles[i], "_test.go") || isGenerated(file) {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || !fn.Name.IsExported() {
					continue
				}
				obj := p.TypesInfo.Defs[fn.Name]
				if obj == nil || used[obj] {
					continue
				}
				if fn.Recv != nil && (implementsStdMethod(obj, ifaces)) {
					continue
				}
				key := short + "." + fn.Name.Name
				if fn.Recv != nil {
					key = short + "." + recvName(fn.Recv) + "." + fn.Name.Name
				}
				out = append(out, finding{key: key, pos: p.Fset.Position(fn.Name.Pos()).String()})
			}
		}
	}
	return out, nil
}

// stdInterfaces resolves stdInterfaceNames (plus the universe's error) from the packages' import graph; a std
// package nothing imports contributes nothing, which is right: nothing can call through it either.
func stdInterfaces(pkgs []*packages.Package) []*types.Interface {
	out := []*types.Interface{types.Universe.Lookup("error").Type().Underlying().(*types.Interface)}
	seen := map[string]bool{}
	var visit func(p *packages.Package)
	visit = func(p *packages.Package) {
		if seen[p.PkgPath] {
			return
		}
		seen[p.PkgPath] = true
		if names, ok := stdInterfaceNames[p.PkgPath]; ok && p.Types != nil {
			for _, n := range names {
				if obj := p.Types.Scope().Lookup(n); obj != nil {
					if it, ok := obj.Type().Underlying().(*types.Interface); ok {
						out = append(out, it)
					}
				}
			}
		}
		for _, imp := range p.Imports {
			visit(imp)
		}
	}
	for _, p := range pkgs {
		visit(p)
	}
	return out
}

// implementsStdMethod reports whether the method is one that makes its receiver satisfy a standard-library
// interface the module relies on implicitly.
func implementsStdMethod(obj types.Object, std []*types.Interface) bool {
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return false
	}
	recv := sig.Recv().Type()
	for _, it := range std {
		if it.NumMethods() == 0 {
			continue
		}
		hasName := false
		for i := 0; i < it.NumMethods(); i++ {
			if it.Method(i).Name() == fn.Name() {
				hasName = true
				break
			}
		}
		if !hasName {
			continue
		}
		if types.Implements(recv, it) || types.Implements(types.NewPointer(recv), it) {
			return true
		}
	}
	return false
}

func recvName(fl *ast.FieldList) string {
	if fl == nil || len(fl.List) == 0 {
		return ""
	}
	t := fl.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch x := t.(type) {
	case *ast.IndexExpr:
		t = x.X
	case *ast.IndexListExpr:
		t = x.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}

func isGenerated(f *ast.File) bool {
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "// Code generated ") && strings.HasSuffix(c.Text, " DO NOT EDIT.") {
				return true
			}
		}
	}
	return false
}

func readBaseline(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[line] = true
	}
	return out, sc.Err()
}

func writeBaseline(path string, findings []finding) error {
	var b strings.Builder
	b.WriteString("# Exported internal/ API with no production caller when tools/unusedapi was introduced.\n")
	b.WriteString("# This list only shrinks: delete the code or wire it in, then remove the line. Never add to it.\n")
	for _, f := range findings {
		b.WriteString(f.key)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
