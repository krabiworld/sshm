package ui

import (
	"os"
	"os/exec"

	tea "charm.land/bubbletea/v2"
)

func (m model) connectSsh(name string) tea.Cmd {
	var (
		server = m.config.Get(name)
		binary string
		args   = []string{}
		err    error
	)

	if server.Password != "" {
		binary, err = exec.LookPath("sshpass")
		args = append(args, "-d", "3", "ssh", "-o", "StrictHostKeyChecking=no")
	} else {
		binary, err = exec.LookPath("ssh")
	}
	if err != nil {
		panic(err)
	}

	args = append(args, server.Address)

	cmd := exec.Command(binary, args...)

	cmd.Env = os.Environ()
	for i, env := range cmd.Env {
		if len(env) >= 5 && env[:5] == "TERM=" {
			cmd.Env[i] = "TERM=xterm-256color"
			break
		}
	}

	if server.Password != "" {
		r, w, err := os.Pipe()
		if err != nil {
			panic(err)
		}

		defer r.Close()

		cmd.ExtraFiles = []*os.File{r}

		password, err := m.crypto.Decrypt(server.Password)
		if err != nil {
			w.Close()
			panic(err)
		}

		go func() {
			defer w.Close()
			_, _ = w.Write([]byte(password))
		}()
	}

	return tea.ExecProcess(cmd, nil)
}

func (m model) copyId(name string) tea.Cmd {
	binary, err := exec.LookPath("ssh-copy-id")
	if err != nil {
		panic(err)
	}

	server := m.config.Get(name)

	return tea.ExecProcess(exec.Command(binary, []string{server.Address}...), nil)
}
