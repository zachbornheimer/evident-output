// Package cutrelease runs tools/scripts/cut-release.sh against a scratch repo.
package cutrelease

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachbornheimer/evident-output/v2/tools/gitenv"
)

const (
	rootModule = "github.com/zachbornheimer/evident-output/v2"
	mcpModule  = "github.com/zachbornheimer/evident-output/mcp/v2"
	releaseTag = "v2.0.0"
	mcpTag     = "mcp/" + releaseTag
	versionID  = "2.0.0"
)

func TestPublishedMCPDropsReplace(t *testing.T) {
	repo := cut(t, unreleasedChangelog())
	published := taggedFile(t, repo, mcpTag, "mcp/go.mod")
	if moduleHasReplace(published) {
		t.Errorf("%s:mcp/go.mod still has a replace directive:\n%s", mcpTag, published)
	}
	if !moduleRequires(published, rootModule, releaseTag) {
		t.Errorf("%s:mcp/go.mod does not require %s %s:\n%s", mcpTag, rootModule, releaseTag, published)
	}
	rootMCP := taggedFile(t, repo, releaseTag, "mcp/go.mod")
	if !moduleHasReplace(rootMCP) {
		t.Errorf("root tag %s mcp/go.mod lost its local replace:\n%s", releaseTag, rootMCP)
	}
	if commitOf(t, repo, mcpTag+"^") != commitOf(t, repo, releaseTag+"^{commit}") {
		t.Errorf("%s is not tagged one commit after %s", mcpTag, releaseTag)
	}
}

func TestChangelogPromotesUnreleased(t *testing.T) {
	repo := cut(t, unreleasedChangelog())
	released := taggedFile(t, repo, releaseTag, "CHANGELOG.md")
	if !changelogPromoted(released, versionID) {
		t.Errorf("tagged changelog was not promoted from ## [Unreleased]:\n%s", released)
	}
}

func unreleasedChangelog() string {
	return "# Changelog\n\n## [Unreleased]\n\n- first\n"
}

func moduleHasReplace(goMod string) bool {
	for _, line := range strings.Split(goMod, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "replace ") {
			return true
		}
	}
	return false
}

func moduleRequires(goMod, module, version string) bool {
	needle := "require " + module + " " + version
	for _, line := range strings.Split(goMod, "\n") {
		if strings.TrimSpace(line) == needle {
			return true
		}
	}
	return false
}

func changelogPromoted(body, version string) bool {
	return strings.Contains(body, "## ["+version+"] - ") && !strings.Contains(body, "## [Unreleased]")
}

func cut(t *testing.T, changelog string) string {
	t.Helper()
	repo := scratchRepo(t, changelog)
	cmd := exec.Command("bash", "tools/scripts/cut-release.sh")
	cmd.Dir = repo
	cmd.Env = append(gitenv.Scrub(os.Environ()),
		"VERSION="+releaseTag,
		"CUT_RELEASE_PUSH=0",
		"GOPROXY=file://"+fileProxy(t),
		"GOSUMDB=off",
		"GOFLAGS=-modcacherw",
		"GOMODCACHE="+t.TempDir(),
		"GOTOOLCHAIN=local",
		"GOWORK=off",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cut-release.sh: %v\n%s", err, out)
	}
	return repo
}

func taggedFile(t *testing.T, repo, tag, path string) string {
	t.Helper()
	return git(t, repo, "show", tag+":"+path)
}

func commitOf(t *testing.T, repo, rev string) string {
	t.Helper()
	return git(t, repo, "rev-parse", rev)
}

func scratchRepo(t *testing.T, changelog string) string {
	t.Helper()
	dir := t.TempDir()
	writeTree(t, dir, releaseTree(t, changelog))
	git(t, dir, "init", "--quiet", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--quiet", "-m", "chore: scratch")
	return dir
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func releaseTree(t *testing.T, changelog string) map[string]string {
	t.Helper()
	script, err := os.ReadFile(filepath.Join("..", "cut-release.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"tools/scripts/cut-release.sh":    string(script),
		"go.mod":                          "module " + rootModule + "\n\ngo 1.25.0\n",
		"evo.go":                          "package evo\n",
		"internal/project/wire/stream.go": "package wire\n\nconst Release = \"v1.0.0\"\n",
		"tools/scripts/sync-release-pins/main.go":     "package main\n\nfunc main() {}\n",
		"testdata/api_golden.txt":                     "api\n",
		"CHANGELOG.md":                                changelog,
		"mcp/internal/agent/sections/sections.go":     "package sections\n",
		"mcp/go.mod":                                  "module " + mcpModule + "\n\ngo 1.25.0\n\nrequire " + rootModule + " " + releaseTag + "\n\nreplace " + rootModule + " => ..\n",
		"README.md":                                   "# scratch\n",
		"mcp/docs/mcp.md":                             "# mcp\n",
		"mcp/internal/agent/sections/embedded/mcp.md": "# mcp\n",
		"mcp/skills/skill.md":                         "# skill\n",
		"mcp/integrations/integration.md":             "# integration\n",
		"mcp/internal/buildversion/buildversion.go":   "package buildversion\n",
		"mcp/main.go":                                 "package main\n\nimport _ \"" + rootModule + "\"\n\nfunc main() {}\n",
	}
}

func fileProxy(t *testing.T) string {
	t.Helper()
	proxy := t.TempDir()
	dir := filepath.Join(proxy, filepath.FromSlash(rootModule), "@v")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	goMod := "module " + rootModule + "\n\ngo 1.25.0\n"
	writeProxyText(t, dir, "list", releaseTag+"\n")
	writeProxyText(t, dir, releaseTag+".info", `{"Version":"`+releaseTag+`","Time":"2026-01-01T00:00:00Z"}`)
	writeProxyText(t, dir, releaseTag+".mod", goMod)
	writeProxyZip(t, dir, goMod)
	return proxy
}

func writeProxyText(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeProxyZip(t *testing.T, dir, goMod string) {
	t.Helper()
	archive, err := os.Create(filepath.Join(dir, releaseTag+".zip"))
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(archive)
	for name, content := range map[string]string{"go.mod": goMod, "evo.go": "package evo\n"} {
		w, err := zw.Create(rootModule + "@" + releaseTag + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitenv.Command(dir, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
