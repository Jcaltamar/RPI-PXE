package domain

type DeploymentMode string

const (
	NewDeployment             DeploymentMode = "new"
	IdentityPreservingRestore DeploymentMode = "restore"
)

func (m DeploymentMode) Valid() bool { return m == NewDeployment || m == IdentityPreservingRestore }
func (m DeploymentMode) Validate() error {
	if !m.Valid() {
		return NewError("validation", "invalid deployment mode")
	}
	return nil
}

type Deployment struct {
	Identity DeviceIdentity
	Mode     DeploymentMode
	Image    ImageFacts
}

func (d Deployment) Validate() error {
	if err := d.Identity.Validate(); err != nil {
		return err
	}
	if err := d.Mode.Validate(); err != nil {
		return err
	}
	return d.Image.Validate()
}
