package testkit

import (
	"context"
	"time"

	"github.com/ebenezer/rpi-pxe/internal/application"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type Facts struct {
	Value application.Facts
	Err   error
}

func (f Facts) Inventory(context.Context) (application.Facts, error) { return f.Value, f.Err }

type Storage struct {
	Value string
	Err   error
	Calls []domain.ID
}

func (f *Storage) Resolve(_ context.Context, id domain.ID) (string, error) {
	f.Calls = append(f.Calls, id)
	return f.Value, f.Err
}

type Privileged struct {
	Calls []domain.Effect
	Err   error
}

func (f *Privileged) Plan(_ context.Context, effect domain.Effect) error {
	f.Calls = append(f.Calls, effect)
	return f.Err
}
func (*Privileged) MutationCalls() int { return 0 }

type Journal struct {
	Plans []domain.Plan
	Err   error
}

func (f *Journal) Record(_ context.Context, plan domain.Plan) error {
	f.Plans = append(f.Plans, plan)
	return f.Err
}

type Catalog struct {
	Value domain.Compatibility
	Err   error
	Calls []domain.ID
}

func (f *Catalog) Find(_ context.Context, id domain.ID) (domain.Compatibility, error) {
	f.Calls = append(f.Calls, id)
	return f.Value, f.Err
}

type FixedClock struct{ Value time.Time }

func (c FixedClock) Now() time.Time { return c.Value }

type IDs struct{ Value domain.ID }

func (i IDs) NewID() domain.ID { return i.Value }

func Plan(id string, effects ...domain.Effect) domain.Plan {
	return domain.Plan{ID: id, Effects: effects, Rollback: "test rollback"}
}
func Compatibility(status domain.SupportStatus, evidence ...domain.Evidence) domain.Compatibility {
	return domain.Compatibility{SchemaVersion: domain.CurrentManifestVersion, Status: status, Evidence: evidence}
}
