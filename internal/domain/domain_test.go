package domain

import "testing"

func TestDomainValues(t *testing.T) {
	validID, _ := NewID("node-01")
	for _, tt := range []struct {
		name, input string
		want        bool
	}{{"valid ID", "node-01", true}, {"space", "node 01", false}, {"path dot", "..", false}} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewID(tt.input)
			if (err == nil) != tt.want {
				t.Fatalf("NewID(%q) error = %v", tt.input, err)
			}
		})
	}
	for _, tt := range []struct {
		name string
		err  error
	}{
		{"invalid mode", DeploymentMode("copy").Validate()},
		{"invalid image", (ImageFacts{ID: validID, Architecture: "arm64"}).Validate()},
		{"invalid plan", (Plan{ID: "p", Effects: []Effect{"shell"}, Rollback: "none"}).Validate()},
		{"unknown manifest schema", (Manifest{SchemaVersion: 2, Kind: "image", ID: validID}).Validate()},
		{"invalid backup", (BackupMetadata{ID: validID}).Validate()},
		{"incomplete compatibility", (Compatibility{SchemaVersion: 1, Status: Supported, Evidence: []Evidence{{Approved: true}, {Approved: false}}}).Validate()},
		{"unknown error kind", NewError("unexpected", "bad").Validate()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestIdentityAndDeploymentModes(t *testing.T) {
	id, _ := NewID("pi-01")
	identity := DeviceIdentity{DeploymentID: id, Hostname: "pi-01", Address: "192.0.2.10"}
	for _, tt := range []struct {
		name  string
		value Deployment
		want  bool
	}{
		{"new deployment", Deployment{Identity: identity, Mode: NewDeployment, Image: ImageFacts{ID: id, Architecture: "arm64", OS: "current", Deployable: true}}, true},
		{"identity preserving restore", Deployment{Identity: identity, Mode: IdentityPreservingRestore, Image: ImageFacts{ID: id, Architecture: "arm64", OS: "current", Deployable: true}}, true},
		{"invalid address", Deployment{Identity: DeviceIdentity{DeploymentID: id, Hostname: "pi", Address: "not-an-ip"}, Mode: NewDeployment, Image: ImageFacts{ID: id, Architecture: "arm64", OS: "current", Deployable: true}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if (tt.value.Validate() == nil) != tt.want {
				t.Fatalf("Validate() = %v", tt.value.Validate())
			}
		})
	}
}

func TestPlanManifestBackupAndCompatibility(t *testing.T) {
	id, _ := NewID("backup-01")
	manifest := Manifest{SchemaVersion: CurrentManifestVersion, Kind: "backup", ID: id}
	if err := (Plan{ID: "inventory", Effects: []Effect{ReadFacts, ReportLegacy}, Rollback: "read-only"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := manifest.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (BackupMetadata{ID: id, Verified: true, Manifest: manifest}).Validate(); err != nil {
		t.Fatal(err)
	}
	completeEvidence := EvidenceSet{
		Firmware: Evidence{Approved: true, Reference: "sha256:firmware"},
		Boot:     Evidence{Approved: true, Reference: "sha256:boot"},
		NFS:      Evidence{Approved: true, Reference: "sha256:nfs"},
		GPIO:     Evidence{Approved: true, Reference: "sha256:gpio"},
		Backup:   Evidence{Approved: true, Reference: "sha256:backup"},
		Restore:  Evidence{Approved: true, Reference: "sha256:restore"},
	}
	complete := Compatibility{SchemaVersion: CurrentManifestVersion, Status: Supported, Evidence: completeEvidence.All()}
	if !complete.Deployable() || complete.Validate() != nil {
		t.Fatal("complete compatibility must be deployable")
	}
}
