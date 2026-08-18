package domain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCompatibilityProfileAndRenderFixtures(t *testing.T) {
	for _, name := range []string{"pi4-current-arm64", "pi5-current-arm64"} {
		t.Run(name, func(t *testing.T) {
			bytes, err := os.ReadFile(filepath.Join("..", "..", "testdata", "compatibility", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			profile, err := ParseCompatibilityProfile(bytes)
			if err != nil {
				t.Fatal(err)
			}
			if profile.ID != name || profile.Architecture != "arm64" || profile.Status != Experimental {
				t.Fatalf("profile = %#v", profile)
			}
			config, err := profile.RenderFixtureConfiguration()
			if err != nil {
				t.Fatal(err)
			}
			for label, want := range map[string]string{
				"dnsmasq": "dhcp-range=::,proxy",
				"exports": "ro,fsid=0",
				"boot":    "root=/dev/nfs",
				"gpio":    "gpio=unverified",
			} {
				if !strings.Contains(config[label], want) {
					t.Fatalf("%s = %q, want %q", label, config[label], want)
				}
			}
		})
	}
}

func TestCompatibilityEvidenceFailsClosed(t *testing.T) {
	complete := EvidenceSet{
		Firmware: Evidence{Approved: true, Reference: "sha256:firmware"},
		Boot:     Evidence{Approved: true, Reference: "sha256:boot"},
		NFS:      Evidence{Approved: true, Reference: "sha256:nfs"},
		GPIO:     Evidence{Approved: true, Reference: "sha256:gpio"},
		Backup:   Evidence{Approved: true, Reference: "sha256:backup"},
		Restore:  Evidence{Approved: true, Reference: "sha256:restore"},
	}
	missing := func(gate string) EvidenceSet {
		evidence := complete
		switch gate {
		case "firmware":
			evidence.Firmware.Approved = false
		case "boot":
			evidence.Boot.Approved = false
		case "NFS":
			evidence.NFS.Approved = false
		case "GPIO":
			evidence.GPIO.Approved = false
		case "backup":
			evidence.Backup.Approved = false
		case "restore":
			evidence.Restore.Approved = false
		}
		return evidence
	}
	var cases []struct {
		name     string
		evidence EvidenceSet
		want     SupportStatus
	}
	for _, gate := range []string{"firmware", "boot", "NFS", "GPIO", "backup", "restore"} {
		cases = append(cases, struct {
			name     string
			evidence EvidenceSet
			want     SupportStatus
		}{"missing " + gate, missing(gate), Experimental})
	}
	cases = append(cases,
		struct {
			name     string
			evidence EvidenceSet
			want     SupportStatus
		}{"contradictory NFS", func() EvidenceSet { e := complete; e.NFS.Contradictory = true; return e }(), Unsupported},
		struct {
			name     string
			evidence EvidenceSet
			want     SupportStatus
		}{"unverifiable restore", func() EvidenceSet { e := complete; e.Restore.Reference = ""; return e }(), Experimental},
	)
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.evidence.Status(); got != tt.want {
				t.Fatalf("Status() = %q, want %q", got, tt.want)
			}
			compatibility := Compatibility{SchemaVersion: CurrentManifestVersion, Status: Supported, Evidence: tt.evidence.All()}
			if compatibility.Deployable() {
				t.Fatal("incomplete compatibility was deployable")
			}
		})
	}
}

func TestEvidenceRecordValidationRejectsPrivateData(t *testing.T) {
	valid := EvidenceRecord{SchemaVersion: 1, Gate: "boot", SourceURL: "https://www.raspberrypi.com/documentation/computers/", ToolVersion: "fixture-parser/1", EnvironmentID: "pi4-current-arm64", ArtifactReference: "sha256:boot", Result: "passed", Timestamp: "2026-08-19T00:00:00Z", Approval: "reviewed"}
	for _, tt := range []struct {
		name   string
		record EvidenceRecord
		want   bool
	}{
		{"valid", valid, true},
		{"credential rejected", func() EvidenceRecord { r := valid; r.PrivateLog = "password=secret"; return r }(), false},
		{"unsupported schema", func() EvidenceRecord { r := valid; r.SchemaVersion = 2; return r }(), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if (tt.record.Validate() == nil) != tt.want {
				t.Fatalf("Validate() = %v", tt.record.Validate())
			}
		})
	}
}
