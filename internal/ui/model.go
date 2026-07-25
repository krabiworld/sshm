package ui

import (
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/huh/v2"
	"github.com/krabiworld/sshm/internal/config"
)

type modalType uint8

const (
	modalNone modalType = iota
	modalSearch
	modalCreate
	modalModify
	modalDelete
)

var columns = []table.Column{
	{Title: "Name"},
	{Title: "Address"},
}

type model struct {
	config      *config.Config
	table       table.Model
	searchInput textinput.Model
	form        *huh.Form
	activeModal modalType
	totalWidth  int
	totalHeight int
}

func NewModel(cfg *config.Config) *model {
	m := &model{
		config: cfg,
		table: table.New(
			table.WithColumns(columns),
			table.WithFocused(true),
		),
		searchInput: textinput.New(),
	}

	m.updateTable()

	return m
}
