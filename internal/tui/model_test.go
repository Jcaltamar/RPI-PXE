package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ebenezer/rpi-pxe/internal/application"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type fakeService struct {
	plan  domain.Plan
	err   error
	calls int
}

func (s *fakeService) Inventory(context.Context) (domain.Plan, error) {
	s.calls++
	return s.plan, s.err
}

func TestModelUpdateInventoryPreviewAndConfirmationBoundary(t *testing.T) {
	service := &fakeService{plan: inventoryPlan()}
	model := New(service)

	updated, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if command == nil || model.state != loading || service.calls != 0 {
		t.Fatalf("inventory request = state %v command %v calls %d", model.state, command != nil, service.calls)
	}

	updated, _ = model.Update(command())
	model = updated.(Model)
	if model.state != preview || service.calls != 1 || !strings.Contains(model.View(), "read-facts") {
		t.Fatalf("inventory preview = %v %q", model.state, model.View())
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.state != confirmation || !strings.Contains(model.View(), "Confirm") {
		t.Fatalf("confirmation boundary = %v %q", model.state, model.View())
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.state != complete || service.calls != 1 || !strings.Contains(model.View(), "No host changes") {
		t.Fatalf("confirmation must not mutate: state %v calls %d", model.state, service.calls)
	}
}

func TestModelUpdateRendersSafetyStates(t *testing.T) {
	for _, tt := range []struct {
		name    string
		service *fakeService
		message tea.Msg
		want    state
		text    string
	}{
		{"validation findings", &fakeService{plan: domain.Plan{ID: "inventory-r1", Effects: []domain.Effect{domain.ReadFacts}, Rollback: "none", Findings: []string{"storage requires attention"}}}, inventoryResult{}, preview, "storage requires attention"},
		{"unavailable", &fakeService{}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")}, unavailable, "unavailable"},
		{"cancelled", &fakeService{}, tea.KeyMsg{Type: tea.KeyEsc}, cancelled, "Cancelled"},
		{"interrupted", &fakeService{}, interruptedMsg{}, interrupted, "Interrupted"},
		{"error", &fakeService{err: errors.New("facts unavailable")}, inventoryResult{err: errors.New("facts unavailable")}, failed, "facts unavailable"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			model := New(tt.service)
			if _, ok := tt.message.(inventoryResult); ok {
				model.state = loading
				tt.message = inventoryResult{plan: tt.service.plan, err: tt.service.err}
			}
			updated, _ := model.Update(tt.message)
			model = updated.(Model)
			if model.state != tt.want || !strings.Contains(model.View(), tt.text) {
				t.Fatalf("state %v view %q", model.state, model.View())
			}
		})
	}
}

func TestMaskedSecretNeverRendersValue(t *testing.T) {
	model := New(&fakeService{})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("secret")})
	model = updated.(Model)
	if strings.Contains(model.View(), "secret") || !strings.Contains(model.View(), "******") {
		t.Fatalf("secret leaked in view %q", model.View())
	}
}

func TestModelDependsOnlyOnInboundService(t *testing.T) {
	service := &fakeService{plan: inventoryPlan()}
	model := New(service)
	updated, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.(Model).service != service || command == nil {
		t.Fatal("model did not retain inbound service")
	}
	_, _ = updated.Update(command())
	if service.calls != 1 {
		t.Fatalf("inbound service calls = %d", service.calls)
	}
}

func inventoryPlan() domain.Plan {
	return domain.Plan{ID: "inventory-r1", Effects: []domain.Effect{domain.ReadFacts, domain.ReportLegacy}, Rollback: "none: read-only"}
}

var _ application.Service = (*fakeService)(nil)
