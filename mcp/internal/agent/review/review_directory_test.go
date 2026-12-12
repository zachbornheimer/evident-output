package review_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/review"
)

func TestGoDirectory_MergesTwoFiles(t *testing.T) {
	dir := t.TempDir()
	a := `package a
import evo "github.com/zachbornheimer/evident-output/v2"
func f(task *evo.TaskHandle) { task.Warn("a") }
`
	b := `package b
import evo "github.com/zachbornheimer/evident-output/v2"
func f(task *evo.TaskHandle) { task.Warn("b") }
`
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(a), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte(b), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := review.GoDirectory(dir)
	if err != nil {
		t.Fatalf("GoDirectory: %v", err)
	}
	var sawA, sawB bool
	for _, f := range res.Findings {
		if f.RuleID != "API-032" {
			continue
		}
		if strings.Contains(f.File, "a.go") {
			sawA = true
		}
		if strings.Contains(f.File, "b.go") {
			sawB = true
		}
	}
	if !sawA || !sawB {
		t.Fatalf("directory review must merge both files, got %+v", res.Findings)
	}
}

func TestGoDirectory_FillsPinFromGoMod(t *testing.T) {
	dir := t.TempDir()
	mod := "module app\n\nrequire github.com/zachbornheimer/evident-output/v2 v0.4.6\nreplace github.com/zachbornheimer/evident-output/v2 => ./evo\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "evo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := review.GoDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if res.ModuleVersion != "v0.4.6" || res.DesiredVersion != "v0.4.6" {
		t.Fatalf("pin fields: %+v", res)
	}
	if res.ReplacePath != filepath.Join(dir, "evo") {
		t.Fatalf("ReplacePath=%q", res.ReplacePath)
	}
}

// TestGoDirectory_SkipsIgnoredSubtree pins the ignoreMarker contract: a
// directory that carries it is out of review scope, so a corpus whose text
// another document owns — a doc fence synced into a fixture — is not
// reported on. The owning test reviews its current-dialect members directly.
func TestGoDirectory_SkipsIgnoredSubtree(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "fixtures")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package a\nimport evo \"github.com/zachbornheimer/evident-output/v2\"\nfunc f(task *evo.TaskHandle) { task.Warn(\"a\") }\n"
	if err := os.WriteFile(filepath.Join(sub, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	reviewed, err := review.GoDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviewed.Findings) == 0 {
		t.Fatal("without the marker the subtree must be reviewed")
	}
	if err := os.WriteFile(filepath.Join(sub, ".evoreviewignore"), []byte("# fixture corpus\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	skipped, err := review.GoDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped.Findings) != 0 {
		t.Fatalf("a directory carrying the marker must be out of scope, got %+v", skipped.Findings)
	}
}
