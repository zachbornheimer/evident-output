package evo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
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
	set := token.NewFileSet()
	pkgs, err := parser.ParseDir(set, moduleRoot(t), rootNonTestGo, 0)
	if err != nil {
		t.Fatalf("parse package evo: %v", err)
	}
	pkg := pkgs["evo"]
	if pkg == nil {
		t.Fatal("parsed tree has no package evo")
	}
	var specs []*ast.TypeSpec
	for _, file := range pkg.Files {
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
