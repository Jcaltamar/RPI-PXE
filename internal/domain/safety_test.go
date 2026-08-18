package domain

import (
	"strings"
	"testing"
	"time"
)

func TestPlanCanonicalizesEquivalentEffects(t *testing.T) {
	left := Plan{ID: "inventory-facts-1", Effects: []Effect{ReportLegacy, ReadFacts}, Rollback: "read-only", FactRevision: "facts-1", CreatedAt: time.Unix(1, 0)}
	right := Plan{ID: "inventory-facts-1", Effects: []Effect{ReadFacts, ReportLegacy}, Rollback: "read-only", FactRevision: "facts-1", CreatedAt: time.Unix(2, 0)}
	leftBytes, leftDigest, err := left.Canonical()
	if err != nil {
		t.Fatal(err)
	}
	rightBytes, rightDigest, err := right.Canonical()
	if err != nil {
		t.Fatal(err)
	}
	if string(leftBytes) != string(rightBytes) || leftDigest != rightDigest {
		t.Fatalf("equivalent plans differed: %s %s", leftDigest, rightDigest)
	}
	if strings.Contains(string(leftBytes), "CreatedAt") || strings.Contains(string(leftBytes), "1970") {
		t.Fatalf("timestamp persisted in canonical plan: %s", leftBytes)
	}
}
func TestCanonicalPayloadExcludesSecretSentinel(t *testing.T) {
	const sentinel = "slice-0b-secret-sentinel"
	plan := Plan{ID: "inventory-facts-1", Effects: []Effect{ReadFacts}, Rollback: "read-only"}
	bytes, _, err := plan.Canonical()
	if err != nil || strings.Contains(string(bytes), sentinel) {
		t.Fatalf("canonical plan leaked secret or failed: %s, %v", bytes, err)
	}
}

func TestCanonicalPayloadRejectsSecretBearingValue(t *testing.T) {
	secret := secretBearingValue{Value: "slice-0b-secret-sentinel"}
	if _, _, err := canonical(secret); err == nil {
		t.Fatal("secret-bearing value serialized")
	}
}

type secretBearingValue struct{ Value string }

func (secretBearingValue) MarshalJSON() ([]byte, error) {
	return nil, NewError("validation", "secret cannot serialize")
}

func TestManifestCanonicalRejectsUnsupportedSchema(t *testing.T) {
	id, _ := NewID("image-1")
	manifest := Manifest{SchemaVersion: CurrentManifestVersion, Kind: "image", ID: id}
	if _, _, err := manifest.Canonical(); err != nil {
		t.Fatal(err)
	}
	manifest.SchemaVersion++
	if _, _, err := manifest.Canonical(); err == nil {
		t.Fatal("unsupported schema was accepted")
	}
}
func TestConflictsFailClosed(t *testing.T) {
	candidate := DeviceIdentity{DeploymentID: "target", Hostname: "target", Address: "192.0.2.10"}
	for _, tt := range []struct {
		name    string
		records []DeviceIdentity
		want    bool
	}{
		{"active address", []DeviceIdentity{{DeploymentID: "active", Hostname: "active", Address: "192.0.2.10"}}, true},
		{"reservation hostname", []DeviceIdentity{{DeploymentID: "reserved", Hostname: "target", Address: "192.0.2.11"}}, true},
		{"restore deployment ID", []DeviceIdentity{{DeploymentID: "target", Hostname: "restored", Address: "192.0.2.12"}}, true},
		{"unverifiable discovered record", []DeviceIdentity{{DeploymentID: "unknown", Hostname: "unknown", Address: "not-an-address"}}, true},
		{"distinct record", []DeviceIdentity{{DeploymentID: "other", Hostname: "other", Address: "192.0.2.11"}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Conflicts(candidate, tt.records); (got != nil) != tt.want {
				t.Fatalf("Conflicts() = %v, want conflict %t", got, tt.want)
			}
		})
	}
}
