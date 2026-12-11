package evo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// contractSectionCitation is the one grammar for a changelog cite.
// FindAllStringSubmatch returns only the last repeat of a capture group, so a
// slash-continued cite is one match and sectionIDs reads every id from it.
type contractCite struct {
	cite *regexp.Regexp
	id   *regexp.Regexp
}

func (c contractCite) sectionIDs(line string) []string {
	var ids []string
	for _, match := range c.cite.FindAllStringSubmatch(line, -1) {
		ids = append(ids, c.id.FindAllString(match[1], -1)...)
	}
	return ids
}

var contractSectionCitation = contractCite{
	cite: regexp.MustCompile(`(?i)(?:§\s?|\bcontract(?:\.md)?\s+sections?\s+)(\d+(?:\.\d+)*(?:\s*/\s*§\s?\d+(?:\.\d+)*)*)`),
	id:   regexp.MustCompile(`\d+(?:\.\d+)*`),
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
		for _, id := range contractSectionCitation.sectionIDs(line) {
			if known[id] {
				continue
			}
			t.Errorf("CHANGELOG.md:%d cites contract section %s, absent from CONTRACT.md: %s", lineNo, id, line)
		}
		lineNo++
	}
}
