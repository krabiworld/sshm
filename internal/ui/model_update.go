package ui

import (
	"fmt"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/krabiworld/sshm/internal/crypto"
	"github.com/krabiworld/sshm/internal/ui/forms"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.totalWidth = msg.Width
		m.totalHeight = msg.Height

		m.recalculateTable()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	if m.crypto == (crypto.Cipher{}) {
		form, cmd := m.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.form = f
		}
		if m.form.State == huh.StateCompleted {
			masterPassword := m.form.GetString(forms.MasterPassword)
			m.crypto = crypto.NewCipher(masterPassword)
		}
		return m, cmd
	}

	// Global
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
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
			if err := m.config.Delete(m.getCurrentServer()); err != nil {
				panic(err)
			}

			m.updateTable()
		})
	}

	// Table
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		switch keyMsg.String() {
		case "enter":
			return m, m.connectSsh(m.getCurrentServer())
		case "ctrl+f":
			m.activeModal = modalSearch
			m.searchInput.Focus()
			return m, textinput.Blink
		case "ctrl+a":
			m.activeModal = modalCreate
			m.form = forms.NewServer(m.config, "")
			return m, m.form.Init()
		case "ctrl+m":
			m.activeModal = modalModify
			m.form = forms.NewServer(m.config, m.getCurrentServer())
			return m, m.form.Init()
		case "ctrl+d":
			m.activeModal = modalDelete
			m.form = forms.NewConfirm(fmt.Sprintf("Are you sure you want to delete %s?", m.getCurrentServer()))
			return m, m.form.Init()
		case "ctrl+i":
			return m, m.copyId(m.getCurrentServer())
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	return m, cmd
}
