package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
)

func canonical(value any) ([]byte, string, error) {
	bytes, err := json.Marshal(value)
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(bytes)
	return bytes, hex.EncodeToString(digest[:]), nil
}

type StorageFacts struct {
	Path, SymlinkTarget                             string
	Mounted, Local, Writable, ApprovedOwner, Device bool
	AvailableBytes, RequiredBytes                   int64
}

func ValidateStorageRoot(f StorageFacts) error {
	if f.Path == "" || f.Device || !f.Mounted || !f.Local || !f.Writable || !f.ApprovedOwner || f.AvailableBytes < f.RequiredBytes || f.SymlinkTarget != "" {
		return NewError("validation", "unsafe storage root")
	}
	return nil
}

func ContainedChild(root, child string) (string, error) {
	if root == "" || filepath.IsAbs(child) || child == "" {
		return "", NewError("validation", "uncontained storage path")
	}
	path := filepath.Clean(filepath.Join(root, child))
	if path == filepath.Clean(root) || !strings.HasPrefix(path, filepath.Clean(root)+string(filepath.Separator)) {
		return "", NewError("validation", "uncontained storage path")
	}
	return path, nil
}

func LegacyCoexistence(paths []string) []string {
	findings := append([]string(nil), paths...)
	sort.Strings(findings)
	return findings
}

func Conflicts(candidate DeviceIdentity, records []DeviceIdentity) error {
	if err := candidate.Validate(); err != nil {
		return err
	}
	for _, record := range records {
		if err := record.Validate(); err != nil {
			return NewError("conflict", "unverifiable identity record")
		}
		if candidate.DeploymentID == record.DeploymentID || candidate.Hostname == record.Hostname || candidate.Address == record.Address {
			return NewError("conflict", "identity or address already exists")
		}
	}
	return nil
}
