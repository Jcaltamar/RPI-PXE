package domain

import (
	"encoding/json"
	"strings"
	"time"
)

// Evidence is a reviewable, non-secret evidence reference for one required gate.
type Evidence struct {
	Approved      bool   `json:"approved"`
	Reference     string `json:"reference"`
	Contradictory bool   `json:"contradictory"`
}

type EvidenceSet struct {
	Firmware, Boot, NFS, GPIO, Backup, Restore Evidence
}

func (e EvidenceSet) All() []Evidence {
	return []Evidence{e.Firmware, e.Boot, e.NFS, e.GPIO, e.Backup, e.Restore}
}
func (e EvidenceSet) Status() SupportStatus {
	for _, item := range e.All() {
		if item.Contradictory {
			return Unsupported
		}
		if !item.Approved || item.Reference == "" {
			return Experimental
		}
	}
	return Supported
}

// EvidenceRecord is the versioned, sanitized review record stored with a matrix entry.
type EvidenceRecord struct {
	SchemaVersion     int    `json:"schema_version"`
	Gate              string `json:"gate"`
	SourceURL         string `json:"source_url"`
	ToolVersion       string `json:"tool_version"`
	EnvironmentID     string `json:"environment_id"`
	ArtifactReference string `json:"artifact_reference"`
	Result            string `json:"result"`
	Timestamp         string `json:"timestamp"`
	Approval          string `json:"approval"`
	PrivateLog        string `json:"-"`
}

func (r EvidenceRecord) Validate() error {
	if r.SchemaVersion != 1 || r.PrivateLog != "" || r.Gate == "" || !strings.HasPrefix(r.SourceURL, "https://") || r.ToolVersion == "" || r.EnvironmentID == "" || !strings.HasPrefix(r.ArtifactReference, "sha256:") || r.Result != "passed" || r.Approval == "" {
		return NewError("validation", "invalid evidence record")
	}
	if _, err := time.Parse(time.RFC3339, r.Timestamp); err != nil {
		return NewError("validation", "invalid evidence timestamp")
	}
	return nil
}

type CompatibilityProfile struct {
	SchemaVersion int               `json:"schema_version"`
	ID            string            `json:"id"`
	Model         string            `json:"model"`
	OS            string            `json:"os"`
	Architecture  string            `json:"architecture"`
	Status        SupportStatus     `json:"status"`
	Firmware      string            `json:"firmware"`
	BootLayout    string            `json:"boot_layout"`
	NFS           string            `json:"nfs"`
	Configuration map[string]string `json:"configuration"`
}

func ParseCompatibilityProfile(bytes []byte) (CompatibilityProfile, error) {
	var profile CompatibilityProfile
	if err := json.Unmarshal(bytes, &profile); err != nil {
		return CompatibilityProfile{}, NewError("validation", "invalid compatibility profile")
	}
	if err := profile.Validate(); err != nil {
		return CompatibilityProfile{}, err
	}
	return profile, nil
}

func (p CompatibilityProfile) Validate() error {
	if p.SchemaVersion != 1 || p.ID == "" || p.Model == "" || p.OS == "" || p.Architecture != "arm64" || !p.Status.Valid() || p.Firmware == "" || p.BootLayout == "" || p.NFS == "" {
		return NewError("validation", "incomplete compatibility profile")
	}
	for _, key := range []string{"dnsmasq", "exports", "boot", "gpio"} {
		if p.Configuration[key] == "" {
			return NewError("validation", "incomplete fixture configuration")
		}
	}
	return nil
}

// RenderFixtureConfiguration is a pure fixture renderer; it never validates or applies host configuration.
func (p CompatibilityProfile) RenderFixtureConfiguration() (map[string]string, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	result := make(map[string]string, len(p.Configuration))
	for key, value := range p.Configuration {
		result[key] = value
	}
	return result, nil
}
