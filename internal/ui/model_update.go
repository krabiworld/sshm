package ui

import (
	"fmt"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/krabiworld/sshm/internal/security"
	"github.com/krabiworld/sshm/internal/ui/forms"
)

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Global
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.totalWidth = msg.Width
		m.totalHeight = msg.Height

		m.recalculateTable()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.activeModal != modalNone {
				m.activeModal = modalNone
				return m, nil
			}
		}
	}

	// Modal
	switch m.activeModal {
	case modalSearch:
		return m.updateSearch(msg)
	case modalCreate, modalModify:
		return m.wrapModal(msg, m.updateServer)
	case modalDelete:
		return m.wrapModal(msg, func() {
			name := m.getCurrentServer()

			if m.config.Get(name).HasPassword {
				if err := security.Delete(name); err != nil {
					panic(err)
				}
			}

			if err := m.config.Delete(name); err != nil {
				panic(err)
			}

			m.updateTable()
		})
	}

	// Table
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		switch keyMsg.String() {
		case "enter":
			return m, m.execute(m.getCurrentServer(), connectionSsh)
		case "s":
			return m, m.execute(m.getCurrentServer(), connectionSftp)
		case "i":
			return m, m.execute(m.getCurrentServer(), connectionSshCopyId)
		case "/":
			m.activeModal = modalSearch
			m.searchInput = textinput.New()
			m.searchInput.Focus()
			return m, textinput.Blink
		case "a":
			m.activeModal = modalCreate
			m.form = forms.NewServer(m.config, "")
			return m, m.form.Init()
		case "e":
			m.activeModal = modalModify
			m.form = forms.NewServer(m.config, m.getCurrentServer())
			return m, m.form.Init()
		case "d":
			m.activeModal = modalDelete
			m.form = forms.NewConfirm(fmt.Sprintf("Are you sure you want to delete %s?", m.getCurrentServer()))
			return m, m.form.Init()
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	return m, cmd
}
