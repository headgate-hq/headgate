// SPDX-License-Identifier: Apache-2.0

// Package contracts_test checks the hash vectors with a second implementation
// of RFC 8785. The first one is tools/contracts/check_contracts.py.
package contracts_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gowebpki/jcs"
)

const auditDomain = "headgate-audit-v1\n"

func TestAuditChainVectors(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("vectors/v1/audit-chain.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var links []struct {
		Event     map[string]json.RawMessage `json:"event"`
		Canonical string                     `json:"canonical"`
	}
	if err := json.Unmarshal(data, &links); err != nil {
		t.Fatalf("decode vectors: %v", err)
	}
	if len(links) == 0 {
		t.Fatal("there are no vectors")
	}

	prevHash := strings.Repeat("0", sha256.Size*2)
	for i, link := range links {
		want := text(t, link.Event["event_hash"])
		if got := text(t, link.Event["prev_hash"]); got != prevHash {
			t.Errorf("event %d: prev_hash = %s, want %s", i+1, got, prevHash)
		}

		delete(link.Event, "event_hash")
		encoded, err := json.Marshal(link.Event)
		if err != nil {
			t.Fatalf("event %d: encode: %v", i+1, err)
		}
		canonical, err := jcs.Transform(encoded)
		if err != nil {
			t.Fatalf("event %d: canonicalize: %v", i+1, err)
		}
		if string(canonical) != link.Canonical {
			t.Errorf("event %d: canonical form\n got %s\nwant %s", i+1, canonical, link.Canonical)
		}
		sum := sha256.Sum256(append([]byte(auditDomain), canonical...))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("event %d: event_hash = %s, want %s", i+1, got, want)
		}
		prevHash = want
	}
}

func text(t *testing.T, raw json.RawMessage) string {
	t.Helper()

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return value
}
