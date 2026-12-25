package lib

import (
	"os"
	"os/exec"
	"os/user"
)

type store struct {
	*exec.Cmd
	F *os.File
	U user.User
	N int
}
type App store
