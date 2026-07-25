package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *model) View() tea.View {
	footer := " [↵] SSH | [s] SFTP | [i] Copy ID | [/] Search | [a] Add | [e] Edit | [d] Delete"

	if m.activeModal == modalSearch {
		footer = lipgloss.JoinHorizontal(lipgloss.Left, " Search", m.searchInput.View())
	}

	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(lipgloss.JoinVertical(
			lipgloss.Left,
			m.table.View(),
			footer,
		)),
	}

	if m.activeModal != modalNone && m.activeModal != modalSearch {
		modalRendered := borderStyle.Render(m.form.View())

		modalWidth := lipgloss.Width(modalRendered)
		modalHeight := lipgloss.Height(modalRendered)

		modalX := (m.totalWidth / 2) - (modalWidth / 2)
		modalY := (m.totalHeight / 2) - (modalHeight / 2)

		layers = append(layers, lipgloss.NewLayer(modalRendered).X(modalX).Y(modalY))
	}

	view := tea.NewView(lipgloss.NewCompositor(layers...).Render())
	view.AltScreen = true
	return view
}
