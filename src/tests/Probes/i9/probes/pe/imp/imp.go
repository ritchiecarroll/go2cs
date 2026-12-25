package imp

import "fmt"

type Runner func() error

func (r Runner) Target() string { return "t" }

func Guard(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("g %v", r)
		}
	}()
	f()
	return nil
}
