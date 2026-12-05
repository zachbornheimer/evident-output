package evo_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// canonicalContractSections is the section count of the canonical contract,
// Linear document 5486349bb6b3 ("Evident Output 1.x — Product +
// Implementation Contract"). docs/contract.md is its checked-in mirror; a
// mirror that is missing a canonical section has silently drifted from the
// source of truth (section 37 was absent while the canonical document had it).
const canonicalContractSections = 37

// contractSectionHeading matches one top-level contract section heading.
var contractSectionHeading = regexp.MustCompile(`(?m)^##\s+(\d+)\.\s+(.+)$`)

func TestContractMirrorCarriesEveryCanonicalSection(t *testing.T) {
	root := moduleRoot(t)
	body, err := os.ReadFile(filepath.Join(root, "docs", "contract.md"))
	if err != nil {
		t.Fatalf("read docs/contract.md: %v", err)
	}

	headings := make(map[int]string, canonicalContractSections)
	for _, match := range contractSectionHeading.FindAllStringSubmatch(string(body), -1) {
		n, err := strconv.Atoi(match[1])
		if err != nil {
			t.Fatalf("unparseable contract section heading %q: %v", match[0], err)
		}
		if prior, duplicate := headings[n]; duplicate {
			t.Errorf("docs/contract.md: section %d appears twice (%q and %q)", n, prior, match[2])
			continue
		}
		headings[n] = strings.TrimSpace(match[2])
	}

	for n := 1; n <= canonicalContractSections; n++ {
		if _, ok := headings[n]; !ok {
			t.Errorf("docs/contract.md: missing canonical section %d (mirror of Linear document 5486349bb6b3)", n)
		}
	}

	if got := headings[31]; got != "Composition: values and dynamic topology (1.2)" {
		t.Errorf("docs/contract.md: section 31 heading = %q, want the canonical %q", got, "Composition: values and dynamic topology (1.2)")
	}
	if got := headings[37]; !strings.HasPrefix(got, "Owner decisions, 2026-10-04") {
		t.Errorf("docs/contract.md: section 37 heading = %q, want the canonical owner-decision heading", got)
	}
}
