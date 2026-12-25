package main

import (
	"os/exec"
	"io/fs"
)

type store struct {
	exec.Cmd
	fs.FileInfo
	E *exec.Error
}
type App store

func main() { println(App{}.E == nil) }
