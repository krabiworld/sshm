package ui

import (
	"sort"
	"strings"

	"charm.land/bubbles/v2/table"
)

func (m *model) updateTable() {
	var rows []table.Row

	servers := m.config.GetAll()
	keys := make([]string, 0, len(servers))
	for server := range servers {
		keys = append(keys, server)
	}
	sort.Strings(keys)

	filter := m.searchInput.Value()

	maxNameLen := len("Name")
	maxAddrLen := len("Address")

	for _, name := range keys {
		server := servers[name]

		if filter != "" {
			if !strings.Contains(name, filter) && !strings.Contains(server.Address, filter) {
				continue
			}
		}

		if len(name) > maxNameLen {
			maxNameLen = len(name)
		}
		if len(server.Address) > maxAddrLen {
			maxAddrLen = len(server.Address)
		}

		rows = append(rows, table.Row{
			name,
			server.Address,
		})
	}

	wasEmpty := len(m.table.Rows()) == 0

	newColumns := []table.Column{
		{Title: "Name", Width: maxNameLen},
		{Title: "Address", Width: maxAddrLen},
	}

	m.table.SetColumns(newColumns)
	m.table.SetRows(rows)

	if wasEmpty && len(rows) > 0 {
		m.table.GotoTop()
	}
}

func (m *model) recalculateTable() {
	m.table.SetHeight(m.calculateHeight())
	m.table.SetWidth(m.calculateWidth())
}

func (m model) calculateWidth() int {
	return m.totalWidth
}

func (m model) calculateHeight() int {
	return m.totalHeight - 1
}
