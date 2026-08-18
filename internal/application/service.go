package application

import (
	"context"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type Service interface {
	Inventory(context.Context) (domain.Plan, error)
}
type InventoryService struct{ Facts HostFacts }

func (s InventoryService) Inventory(ctx context.Context) (domain.Plan, error) {
	if err := ctx.Err(); err != nil {
		return domain.Plan{}, err
	}
	facts, err := s.Facts.Inventory(ctx)
	if err != nil {
		return domain.Plan{}, err
	}
	return domain.Plan{ID: "inventory-" + facts.Revision, Effects: []domain.Effect{domain.ReadFacts, domain.ReportLegacy}, Rollback: "none: read-only", FactRevision: facts.Revision, Findings: domain.LegacyCoexistence(facts.Legacy)}, nil
}
func UnavailableCapability(name string) string {
	return name + " is unavailable in the non-mutating safety foundation"
}
