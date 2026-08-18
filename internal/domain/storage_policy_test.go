package domain

import "testing"

func TestValidateStorageRootFailsClosed(t *testing.T) {
	for _, tt := range []struct {
		name  string
		facts StorageFacts
		want  bool
	}{
		{"approved mounted root", StorageFacts{Path: "/data", Mounted: true, Local: true, Writable: true, ApprovedOwner: true, AvailableBytes: 10, RequiredBytes: 10}, true},
		{"device node", StorageFacts{Path: "/dev/sda", Mounted: true, Local: true, Writable: true, ApprovedOwner: true, Device: true}, false},
		{"symlink root", StorageFacts{Path: "/data", SymlinkTarget: "/outside", Mounted: true, Local: true, Writable: true, ApprovedOwner: true}, false},
		{"unapproved ownership", StorageFacts{Path: "/data", Mounted: true, Local: true, Writable: true}, false},
		{"unmounted", StorageFacts{Path: "/data", Local: true, Writable: true, ApprovedOwner: true}, false},
		{"network share", StorageFacts{Path: "/data", Mounted: true, Writable: true, ApprovedOwner: true}, false},
		{"insufficient capacity", StorageFacts{Path: "/data", Mounted: true, Local: true, Writable: true, ApprovedOwner: true, AvailableBytes: 9, RequiredBytes: 10}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if (ValidateStorageRoot(tt.facts) == nil) != tt.want {
				t.Fatal("unexpected storage validation result")
			}
		})
	}
}
func TestContainedChildAndLegacyCoexistence(t *testing.T) {
	if _, err := ContainedChild("/data", "images/pi-1"); err != nil {
		t.Fatal(err)
	}
	for _, child := range []string{"../escape", "/outside", "images/../../escape"} {
		if _, err := ContainedChild("/data", child); err == nil {
			t.Fatalf("accepted %q", child)
		}
	}
	findings := LegacyCoexistence([]string{"/PXE", "/NFSPXE", "RPi-PXE.conf", "Samba", "exports", "images"})
	if len(findings) != 6 {
		t.Fatalf("findings = %v", findings)
	}
}
