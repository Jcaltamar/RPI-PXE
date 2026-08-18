package application

import (
	"context"
	"github.com/ebenezer/rpi-pxe/internal/domain"
	"time"
)

type Facts struct {
	Revision string
	Legacy   []string
}
type HostFacts interface {
	Inventory(context.Context) (Facts, error)
}
type Storage interface {
	Resolve(context.Context, domain.ID) (string, error)
}
type PrivilegedHost interface {
	Plan(context.Context, domain.Effect) error
}
type RemoteInspector interface {
	Inspect(context.Context, domain.ID) (domain.DeviceIdentity, error)
}
type ImageIntake interface {
	Facts(context.Context, domain.ID) (domain.ImageFacts, error)
}
type OperationJournal interface {
	Record(context.Context, domain.Plan) error
}
type ManifestRepository interface {
	Get(context.Context, domain.ID) (domain.Manifest, error)
}
type CompatibilityCatalog interface {
	Find(context.Context, domain.ID) (domain.Compatibility, error)
}
type Clock interface{ Now() time.Time }
type IDSource interface{ NewID() domain.ID }
