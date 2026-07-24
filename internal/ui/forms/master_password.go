package forms

import "charm.land/huh/v2"

func NewMasterPassword() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key(MasterPassword).
				Title("Master password").
				EchoMode(huh.EchoModePassword).
				Validate(validateIsNotEmpty("Master password")).
				Inline(true),
		),
	).WithWidth(40).WithTheme(FormTheme{})
}
