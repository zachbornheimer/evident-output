package evo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// A repeated capture group keeps only its last id, so a slash-continued cite
// needs two patterns: cite spans the whole cite, id every number inside it.
var (
	contractSectionCite = regexp.MustCompile(`(?i)(?:§\s?|\bcontract(?:\.md)?\s+sections?\s+)(\d+(?:\.\d+)*(?:\s*/\s*§\s?\d+(?:\.\d+)*)*)`)
	contractSectionID   = regexp.MustCompile(`\d+(?:\.\d+)*`)
)

func citedContractSectionIDs(line string) []string {
	var ids []string
	for _, match := range contractSectionCite.FindAllStringSubmatch(line, -1) {
		ids = append(ids, contractSectionID.FindAllString(match[1], -1)...)
	}
	return ids
}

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
		for _, id := range citedContractSectionIDs(line) {
			if !known[id] {
				t.Errorf("CHANGELOG.md:%d cites contract section %s, absent from CONTRACT.md: %s", lineNo, id, line)
			}
		}
		lineNo++
	}
}
