package domain

const CurrentManifestVersion = 1

type Manifest struct {
	SchemaVersion int
	Kind          string
	ID            ID
}

func ParseManifestVersion(version int) (int, error) {
	if version != CurrentManifestVersion {
		return 0, NewError("validation", "unsupported manifest schema")
	}
	return version, nil
}
func (m Manifest) Validate() error {
	if _, err := ParseManifestVersion(m.SchemaVersion); err != nil || m.Kind == "" {
		return NewError("validation", "invalid manifest")
	}
	_, err := NewID(string(m.ID))
	return err
}

func (m Manifest) Canonical() ([]byte, string, error) {
	if err := m.Validate(); err != nil {
		return nil, "", err
	}
	return canonical(struct {
		SchemaVersion int    `json:"schema_version"`
		Kind          string `json:"kind"`
		ID            ID     `json:"id"`
	}{m.SchemaVersion, m.Kind, m.ID})
}
