package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/krabiworld/sshm/internal/config"
	"github.com/krabiworld/sshm/internal/security"
	"github.com/krabiworld/sshm/internal/ui/forms"
)

func (m *model) wrapModal(msg tea.Msg, f func()) (tea.Model, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	switch m.form.State {
	case huh.StateCompleted:
		if m.form.GetBool(forms.Confirmed) {
			f()
		}

		m.activeModal = modalNone
	case huh.StateAborted:
		m.activeModal = modalNone
	}

	return m, cmd
}

func (m *model) updateServer() {
	formName := m.form.GetString(forms.ServerName)
	formAddress := m.form.GetString(forms.ServerAddress)
	formPassword := strings.TrimSpace(m.form.GetString(forms.ServerPassword))

	server := config.Server{Address: formAddress}

	isModify := m.activeModal == modalModify

	var oldName string
	if isModify {
		oldName = m.table.SelectedRow()[0]
	}

	if formPassword != "" {
		server.HasPassword = true

		if err := security.Set(formName, formPassword); err != nil {
			panic(err)
		}
	} else if isModify && m.config.Get(oldName).HasPassword {
		if err := security.Delete(oldName); err != nil {
			panic(err)
		}
	}

	if isModify && oldName != formName {
		m.config.Delete(oldName)

		if server.HasPassword {
			if err := security.Delete(oldName); err != nil {
				panic(err)
			}
		}
	}

	if err := m.config.Set(formName, server); err != nil {
		panic(err)
	}

	m.updateTable()
}
