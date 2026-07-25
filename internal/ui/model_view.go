package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *model) View() tea.View {
	var content string

	if m.activeModal != modalNone && m.activeModal != modalSearch {
		content = lipgloss.Place(
			m.totalWidth,
			m.totalHeight,
			lipgloss.Center,
			lipgloss.Center,
			m.form.View(),
		)
	} else {
		footer := " [↵] SSH | [s] SFTP | [i] Copy ID | [/] Search | [a] Add | [e] Edit | [d] Delete"

		if m.activeModal == modalSearch {
			footer = " Search" + m.searchInput.View()
		}

		content = m.table.View() + "\n" + footer
	}

	view := tea.NewView(content)
	view.AltScreen = true
	return view
}
