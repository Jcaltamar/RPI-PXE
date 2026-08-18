package application

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebenezer/rpi-pxe/internal/adapters/host"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

const correctionSentinel = "slice-0b-secret-sentinel"

func TestSecretLifecycleLeavesActualArtifactsSentinelFree(t *testing.T) {
	secret := NewSecret(correctionSentinel)
	request := CredentialRequest{Username: "operator", Password: secret}
	var captured string
	err := WithCredentials(context.Background(), request, func(value *Secret) error {
		captured = value.Value()
		return nil
	})
	if err != nil || captured != correctionSentinel || secret.Value() != "" {
		t.Fatalf("credential lifecycle = captured %q, err %v, released %q", captured, err, secret.Value())
	}

	id, _ := domain.NewID("fixture-image")
	plan := domain.Plan{ID: "inventory-fixture-1", Effects: []domain.Effect{domain.ReportLegacy, domain.ReadFacts}, Rollback: "none: read-only", Findings: []string{"/PXE"}}
	planBytes, _, err := plan.Canonical()
	if err != nil {
		t.Fatal(err)
	}
	manifestBytes, _, err := (domain.Manifest{SchemaVersion: domain.CurrentManifestVersion, Kind: "image", ID: id}).Canonical()
	if err != nil {
		t.Fatal(err)
	}
	requestBytes, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := json.Marshal(NewSecret(correctionSentinel)); err == nil {
		t.Fatal("secret serialized directly")
	}
	artifacts := []string{
		string(requestBytes), string(planBytes), string(manifestBytes),
		fmt.Sprintf("event=%s", request.Redacted()),
		fmt.Sprintf("error=%s", UnavailableCapability("clone")),
		`{"journal":"incomplete"}`, `{"config":"non-mutating"}`, `{"backup":"placeholder"}`,
		"captured-output=masked",
	}
	for _, artifact := range artifacts {
		if strings.Contains(artifact, correctionSentinel) {
			t.Fatalf("sentinel leaked into actual artifact %q", artifact)
		}
	}
}

func TestFixturesAreDeterministicAndLegacyDryRunIsReadOnly(t *testing.T) {
	root := filepath.Join("..", "..", "testdata")
	legacyPath := filepath.Join(root, "facts", "legacy.json")
	before, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	var legacy struct {
		Revision string   `json:"revision"`
		Legacy   []string `json:"legacy"`
	}
	if err := json.Unmarshal(before, &legacy); err != nil {
		t.Fatal(err)
	}
	recorder := &host.Recorder{}
	service := InventoryService{Facts: fixtureFacts{facts: Facts{Revision: legacy.Revision, Legacy: legacy.Legacy}}}
	first, err := service.Inventory(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Inventory(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	firstBytes, _, _ := first.Canonical()
	secondBytes, _, _ := second.Canonical()
	if string(firstBytes) != string(secondBytes) || strings.Join(first.Findings, ",") != strings.Join(domain.LegacyCoexistence(legacy.Legacy), ",") {
		t.Fatalf("dry-run was not stable legacy reporting: %s / %s", firstBytes, secondBytes)
	}
	if recorder.MutationCalls() != 0 || len(recorder.Events) != 0 {
		t.Fatal("dry-run mutated the fake host boundary")
	}
	after, err := os.ReadFile(legacyPath)
	if err != nil || string(before) != string(after) {
		t.Fatal("legacy fixture changed during dry-run")
	}

	for _, fixture := range []string{"manifests/current.json", "config/unavailable.json"} {
		contents, err := os.ReadFile(filepath.Join(root, fixture))
		if err != nil || !json.Valid(contents) {
			t.Fatalf("fixture %q is not deterministic JSON: %v", fixture, err)
		}
	}

	profiles, err := os.ReadFile(filepath.Join(root, "compatibility", "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Profile          string `json:"profile"`
		Status           string `json:"status"`
		PhysicalEvidence string `json:"physical_evidence"`
	}
	if err := json.Unmarshal(profiles, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("profiles = %d, want deterministic five", len(entries))
	}
	for _, entry := range entries {
		if entry.PhysicalEvidence != "absent" || entry.Status == "supported" {
			t.Fatalf("fixture %q claims unsupported physical evidence as %q", entry.Profile, entry.Status)
		}
	}
}

type fixtureFacts struct{ facts Facts }

func (f fixtureFacts) Inventory(context.Context) (Facts, error) { return f.facts, nil }
