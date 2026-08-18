// Package tui adapts the inventory service to Bubble Tea without host-effect adapters.
package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ebenezer/rpi-pxe/internal/application"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type state uint8

const (
	inventory state = iota
	loading
	preview
	confirmation
	complete
	unavailable
	cancelled
	interrupted
	failed
)

type Model struct {
	service application.Service
	state   state
	plan    domain.Plan
	err     error
	form    inventoryForm
}

type inventoryResult struct {
	plan domain.Plan
	err  error
}

type interruptedMsg struct{}

func New(service application.Service) Model { return Model{service: service, state: inventory} }
func (m Model) Init() tea.Cmd               { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.updateKey(msg)
	case inventoryResult:
		if msg.err != nil {
			m.state, m.err = failed, msg.err
		} else {
			m.state, m.plan = preview, msg.plan
		}
	case interruptedMsg:
		m.state = interrupted
	}
	return m, nil
}

func (m Model) requestInventory() tea.Cmd {
	return func() tea.Msg {
		plan, err := m.service.Inventory(context.Background())
		return inventoryResult{plan: plan, err: err}
	}
}
