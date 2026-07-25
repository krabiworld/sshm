package security

import "github.com/zalando/go-keyring"

const service = "SSHM"

func Get(name string) (string, error) {
	return keyring.Get(service, name)
}

func Set(name, password string) error {
	return keyring.Set(service, name, password)
}

func Delete(name string) error {
	return keyring.Delete(service, name)
}
