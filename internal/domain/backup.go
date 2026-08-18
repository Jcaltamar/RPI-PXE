package domain

type BackupMetadata struct {
	ID       ID
	Verified bool
	Manifest Manifest
}

func (b BackupMetadata) Validate() error {
	if _, err := NewID(string(b.ID)); err != nil {
		return err
	}
	return b.Manifest.Validate()
}
