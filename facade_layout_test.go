package evo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputIsNotAnAlias(t *testing.T) {
	if isAlias(typeSpecNamed(rootTypeSpecs(t), "Output")) {
		t.Fatal("Output is a type alias")
	}
}

func TestRunIsDefinedStruct(t *testing.T) {
	if !isDefinedStruct(typeSpecNamed(rootTypeSpecs(t), "Run")) {
		t.Fatal("Run must be a defined struct in package evo")
	}
}

func isAlias(spec *ast.TypeSpec) bool {
	return spec != nil && spec.Assign.IsValid()
}

func isDefinedStruct(spec *ast.TypeSpec) bool {
	if spec == nil || spec.Assign.IsValid() {
		return false
	}
	_, ok := spec.Type.(*ast.StructType)
	return ok
}

func rootTypeSpecs(t *testing.T) []*ast.TypeSpec {
	t.Helper()
	root := moduleRoot(t)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read package evo: %v", err)
	}
	set := token.NewFileSet()
	var specs []*ast.TypeSpec
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatalf("stat %s: %v", entry.Name(), err)
		}
		if !rootNonTestGo(info) {
			continue
		}
		file, err := parser.ParseFile(set, filepath.Join(root, entry.Name()), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		specs = append(specs, typeSpecsIn(file)...)
	}
	return specs
}

func rootNonTestGo(info os.FileInfo) bool {
	name := info.Name()
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func typeSpecsIn(file *ast.File) []*ast.TypeSpec {
	var specs []*ast.TypeSpec
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			specs = append(specs, ts)
		}
	}
	return specs
}

func typeSpecNamed(specs []*ast.TypeSpec, name string) *ast.TypeSpec {
	for _, spec := range specs {
		if spec.Name != nil && spec.Name.Name == name {
			return spec
		}
	}
	return nil
}
