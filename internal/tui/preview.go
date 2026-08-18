package tui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	switch m.state {
	case inventory:
		return fmt.Sprintf("Inventory\nCredential: %s\nEnter: inspect facts", m.form.credential.masked())
	case loading:
		return "Inspecting inventory…"
	case preview:
		return m.preview()
	case confirmation:
		return "Confirm dry-run preview\nEnter: acknowledge (no host changes)\nEsc: cancel"
	case complete:
		return "Dry-run complete\nNo host changes were made."
	case unavailable:
		return "Operational capability unavailable in the non-mutating safety foundation."
	case cancelled:
		return "Cancelled. No host changes were made."
	case interrupted:
		return "Interrupted. Review inventory and retry; no host changes were made."
	case failed:
		return fmt.Sprintf("Inventory error: %v", m.err)
	default:
		return "Unavailable"
	}
}

func (m Model) preview() string {
	effects := make([]string, len(m.plan.Effects))
	for i, effect := range m.plan.Effects {
		effects[i] = string(effect)
	}
	findings := "none"
	if len(m.plan.Findings) > 0 {
		findings = strings.Join(m.plan.Findings, "; ")
	}
	return fmt.Sprintf("Dry-run preview\nEffects: %s\nFindings: %s\nRollback: %s\nCredential: %s\nEnter: confirm preview\nEsc: cancel", strings.Join(effects, ", "), findings, m.plan.Rollback, m.form.credential.masked())
}
