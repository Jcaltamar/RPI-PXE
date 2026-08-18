package testkit

import (
	"context"
	"testing"

	"github.com/ebenezer/rpi-pxe/internal/application"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

func TestFakesRecordTypedCalls(t *testing.T) {
	id, _ := domain.NewID("test")
	storage := Storage{}
	journal := &Journal{}
	catalog := Catalog{Value: domain.Compatibility{SchemaVersion: 1, Status: domain.Experimental}}
	if _, err := storage.Resolve(context.Background(), id); err != nil || storage.Calls[0] != id {
		t.Fatal("storage did not record typed ID")
	}
	if err := journal.Record(context.Background(), domain.Plan{ID: "p"}); err != nil || len(journal.Plans) != 1 {
		t.Fatal("journal did not record typed plan")
	}
	if _, err := catalog.Find(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	var _ application.Storage = &storage
	var _ application.OperationJournal = journal
	var _ application.CompatibilityCatalog = &catalog
}
