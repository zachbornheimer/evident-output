package main

import "testing"

func TestNegotiateProtocol(t *testing.T) {
	if got := negotiateProtocol(""); got != defaultProtocol {
		t.Fatalf("empty client: got %s", got)
	}
	if got := negotiateProtocol("2025-03-26"); got != "2025-03-26" {
		t.Fatalf("known client: got %s", got)
	}
	if got := negotiateProtocol("2099-01-01"); got != latestProtocol {
		t.Fatalf("unknown client: got %s", got)
	}
}

func TestAdvertisedChecksumURI(t *testing.T) {
	listed := advertisedResources()
	if listed[2]["uri"] != uriCatalogChecksum {
		t.Fatalf("list/read URI drifted: %v", listed[2]["uri"])
	}
}
