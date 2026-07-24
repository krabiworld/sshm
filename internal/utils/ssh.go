package utils

import "os"

const (
	sshDir                 = "~/.ssh"
	sshDirPerm os.FileMode = 0700
)

func CreateSshDir() error {
	return os.MkdirAll(ExpandPath(sshDir), sshDirPerm)
}
