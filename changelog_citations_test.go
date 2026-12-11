package evo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// contractSectionCitation matches one contract-section cite in release notes:
// "CONTRACT.md section 7", "contract sections 4", "(CONTRACT §2)".
var contractSectionCitation = regexp.MustCompile(`(?i)(?:§\s?|\bcontract(?:\.md)?\s+sections?\s+)(\d+(?:\.\d+)*)`)

// currentReleaseNotes returns the first ## [version] section of CHANGELOG.md
// and the 1-based line number of its heading. Older notes are out of scope.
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
// CHANGELOG release section cites a contract section CONTRACT.md does not have.
func TestReleaseNotesCiteExistingContractSections(t *testing.T) {
	known := contractSections(t)
	lines, lineNo := currentReleaseNotes(t)
	for _, line := range lines {
		for _, match := range contractSectionCitation.FindAllStringSubmatch(line, -1) {
			section := match[1]
			if !known[section] {
				t.Errorf("CHANGELOG.md:%d cites contract section %s, absent from CONTRACT.md: %s", lineNo, section, line)
			}
		}
		lineNo++
	}
}
