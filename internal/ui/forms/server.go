package forms

import (
	"fmt"

	"charm.land/huh/v2"
	"github.com/krabiworld/sshm/internal/config"
	"github.com/krabiworld/sshm/internal/security"
)

func NewServer(cfg *config.Config, currentName string) *huh.Form {
	var (
		title    = "Add new server"
		name     = currentName
		address  string
		password string
	)

	currentServer := cfg.Get(currentName)
	if currentServer != (config.Server{}) {
		title = "Edit server"
		address = currentServer.Address
		if currentServer.HasPassword {
			p, err := security.Get(currentName)
			if err != nil {
				panic(err)
			}
			password = p
		}
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key(ServerName).
				Title("Name").
				Value(&name).
				Inline(true).
				Validate(func(s string) error {
					if err := validateIsNotEmpty("Name")(s); err != nil {
						return err
					}
					if server := cfg.Get(s); server != (config.Server{}) && currentName != s {
						return fmt.Errorf("A server named %s already exists.", s)
					}
					return nil
				}),
			huh.NewInput().
				Key(ServerAddress).
				Title("Address").
				Value(&address).
				Inline(true).
				Validate(validateIsNotEmpty("Address")),
			huh.NewInput().
				Key(ServerPassword).
				Title("Password").
				EchoMode(huh.EchoModePassword).
				Value(&password).
				Inline(true),
			huh.NewConfirm().
				Key(Confirmed).
				Affirmative("Save").
				Negative("Discard").
				Inline(true),
		).Title(title),
	).WithWidth(80).WithTheme(FormTheme{})
}
