package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/krabiworld/sshm/internal/config"
	"github.com/krabiworld/sshm/internal/ui"
	"github.com/krabiworld/sshm/internal/utils"
)

func main() {
	cfg, err := config.New(utils.ExpandPath("~/.ssh/config.sshm.json"))
	if err != nil {
		panic(err)
	}

	p := tea.NewProgram(ui.NewModel(cfg))
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
	}
}
