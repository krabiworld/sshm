package ui

import (
	"os"
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"github.com/krabiworld/sshm/internal/security"
)

type connectionType string

const (
	connectionSsh       = "ssh"
	connectionSshCopyId = "ssh-copy-id"
	connectionSftp      = "sftp"
)

func (m *model) execute(name string, connType connectionType) tea.Cmd {
	var (
		server = m.config.Get(name)
		binary string
		args   = make([]string, 0, 2)
		env    = os.Environ()
		err    error
	)

	if server.HasPassword {
		binary, err = exec.LookPath("sshpass")
		if err != nil {
			panic(err)
		}

		password, err := security.Get(name)
		if err != nil {
			panic(err)
		}

		env = append(env, "SSHPASS="+password)
		args = append(args, "-e", string(connType), "-o", "StrictHostKeyChecking=no")
	} else {
		binary, err = exec.LookPath(string(connType))
		if err != nil {
			panic(err)
		}
	}

	args = append(args, server.Address)

	cmd := exec.Command(binary, args...)
	cmd.Env = env

	return tea.ExecProcess(cmd, nil)
}
