package main

import (
	"context"
	"testing"

	"github.com/ebenezer/rpi-pxe/internal/application"
)

func TestModeFromArgs(t *testing.T) {
	if got := modeFromArgs([]string{"dry-run"}); got != "dry-run" {
		t.Fatalf("mode = %q", got)
	}
}

func TestNewProgramWiresInboundInventoryService(t *testing.T) {
	if program := newProgram(context.Background(), application.InventoryService{Facts: noFacts{}}); program == nil {
		t.Fatal("composition root did not create TUI program")
	}
}
