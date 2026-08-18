package application

import (
	"context"
	"testing"
)

func TestServiceUsesTypedPorts(t *testing.T) {
	var _ Service = InventoryService{}
	var _ HostFacts = fakeFacts{}
	if _, err := (InventoryService{Facts: fakeFacts{}}).Inventory(context.Background()); err != nil {
		t.Fatal(err)
	}
}
func TestInventoryIncludesDeterministicLegacyFindings(t *testing.T) {
	plan, err := (InventoryService{Facts: fakeFacts{}}).Inventory(context.Background())
	if err != nil || plan.FactRevision != "test" || len(plan.Findings) != 1 || plan.Findings[0] != "/PXE" {
		t.Fatalf("Inventory() = %#v, %v", plan, err)
	}
}

func TestInventoryCancellationAndUnavailableCapability(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (InventoryService{Facts: fakeFacts{}}).Inventory(ctx); err == nil {
		t.Fatal("cancelled inventory succeeded")
	}
	if got := UnavailableCapability("deploy"); got == "" {
		t.Fatal("missing unavailable capability reason")
	}
}

type fakeFacts struct{}

func (fakeFacts) Inventory(context.Context) (Facts, error) {
	return Facts{Revision: "test", Legacy: []string{"/PXE"}}, nil
}
