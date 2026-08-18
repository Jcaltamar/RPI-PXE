package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ebenezer/rpi-pxe/internal/application"
	"github.com/ebenezer/rpi-pxe/internal/tui"
)

func modeFromArgs(a []string) string {
	if len(a) == 1 && (a[0] == "inventory" || a[0] == "dry-run") {
		return a[0]
	}
	return "unavailable"
}

type noFacts struct{}

func (noFacts) Inventory(context.Context) (application.Facts, error) {
	return application.Facts{Revision: "empty"}, nil
}

func newProgram(ctx context.Context, service application.Service) *tea.Program {
	return tea.NewProgram(tui.New(service), tea.WithContext(ctx))
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mode := modeFromArgs(os.Args[1:])
	if mode == "unavailable" {
		fmt.Fprintln(os.Stderr, "operational capabilities are unavailable in Slice 0")
		return
	}
	service := application.InventoryService{Facts: noFacts{}}
	if mode == "dry-run" {
		plan, err := service.Inventory(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Println(plan.Summary())
		return
	}
	if _, err := newProgram(ctx, service).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
