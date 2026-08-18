package domain

type SupportStatus string

const (
	Unsupported  SupportStatus = "unsupported"
	Experimental SupportStatus = "experimental"
	Supported    SupportStatus = "supported"
)

func (s SupportStatus) Valid() bool { return s == Unsupported || s == Experimental || s == Supported }

type Compatibility struct {
	SchemaVersion int
	Status        SupportStatus
	Evidence      []Evidence
}

func (c Compatibility) Validate() error {
	if _, err := ParseManifestVersion(c.SchemaVersion); err != nil || !c.Status.Valid() {
		return NewError("validation", "invalid compatibility")
	}
	if c.Status == Supported && !c.Deployable() {
		return NewError("unsupported", "incomplete compatibility evidence")
	}
	return nil
}
func (c Compatibility) Deployable() bool {
	if c.SchemaVersion != CurrentManifestVersion || c.Status != Supported || len(c.Evidence) == 0 {
		return false
	}
	for _, evidence := range c.Evidence {
		if !evidence.Approved || evidence.Reference == "" || evidence.Contradictory {
			return false
		}
	}
	return true
}
