package forms

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func NewConfirm(title string) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Key(Confirmed).
				Title(title).
				WithButtonAlignment(lipgloss.Left),
		),
	).WithWidth(50).WithTheme(FormTheme{})
}
