package evo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// contractSectionCitation matches one contract-section cite. Group 1 is the
// section number. A slash continues the match so a later number is seen too.
var contractSectionCitation = regexp.MustCompile(`(?i)(?:§\s?|\bcontract(?:\.md)?\s+sections?\s+)(\d+(?:\.\d+)*)`)

// currentReleaseNotes returns the first ## [version] section of CHANGELOG.md
// and the 1-based line number of its heading.
func currentReleaseNotes(t *testing.T) (lines []string, firstLine int) {
	t.Helper()
	body, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	all := strings.Split(string(body), "\n")
	start := -1
	for i, line := range all {
		if start < 0 && strings.HasPrefix(line, "## [") {
			start = i
			continue
		}
		if start >= 0 && strings.HasPrefix(line, "## ") {
			return all[start:i], start + 1
		}
	}
	if start < 0 {
		t.Fatal("CHANGELOG.md has no ## [version] release section")
	}
	return all[start:], start + 1
}

func TestReleaseNotesCiteExistingContractSections(t *testing.T) {
	known := contractSections(t)
	lines, lineNo := currentReleaseNotes(t)
	for _, line := range lines {
		for _, match := range contractSectionCitation.FindAllStringSubmatch(line, -1) {
			if !known[match[1]] {
				t.Errorf("CHANGELOG.md:%d cites contract section %s, absent from CONTRACT.md: %s", lineNo, match[1], line)
			}
		}
		lineNo++
	}
}
