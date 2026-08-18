package tui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) updateKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Type == tea.KeyEsc || key.String() == "q" {
		m.state = cancelled
		return m, nil
	}
	if key.Type == tea.KeyRunes {
		m.form.credential.append(string(key.Runes))
		if key.String() == "u" {
			m.state = unavailable
		}
		return m, nil
	}
	if key.Type != tea.KeyEnter {
		return m, nil
	}
	switch m.state {
	case inventory:
		m.state = loading
		return m, m.requestInventory()
	case preview:
		m.state = confirmation
	case confirmation:
		m.state = complete
	}
	return m, nil
}
