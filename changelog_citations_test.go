package evo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// contractSectionCitation is the one grammar for a contract-section cite in
// release notes. Group 1 is the section number. A slash continues the match,
// so a later number in the same cite is seen too.
var contractSectionCitation = regexp.MustCompile(`(?i)(?:§\s?|\bcontract(?:\.md)?\s+sections?\s+)(\d+(?:\.\d+)*)`)

// currentReleaseNotes is the first ## [version] section of CHANGELOG.md,
// lines and the 1-based line number of its heading. Older notes are out of
// scope: a stale citation there is history, not the current release.
func currentReleaseNotes(t *testing.T) (lines []string, firstLine int) {
	t.Helper()
	body, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	all := strings.Split(string(body), "\n")
	start := -1
	for i, line := range all {
		if start < 0 {
			if strings.HasPrefix(line, "## [") {
				start = i
			}
			continue
		}
		if strings.HasPrefix(line, "## ") {
			return all[start:i], start + 1
		}
	}
	if start < 0 {
		t.Fatal("CHANGELOG.md has no ## [version] release section")
	}
	return all[start:], start + 1
}

// TestReleaseNotesCiteExistingContractSections fails when the current
// CHANGELOG release cites a CONTRACT.md section that does not exist.
func TestReleaseNotesCiteExistingContractSections(t *testing.T) {
	known := contractSections(t)
	lines, lineNo := currentReleaseNotes(t)
	for _, line := range lines {
		for _, match := range contractSectionCitation.FindAllStringSubmatch(line, -1) {
			if known[match[1]] {
				continue
			}
			t.Errorf("CHANGELOG.md:%d cites contract section %s, absent from CONTRACT.md: %s", lineNo, match[1], line)
		}
		lineNo++
	}
}
