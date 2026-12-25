package main

import "fmt"

func work() (err error) {
	defer func() error { err = fmt.Errorf("e"); return err }()
	return nil
}

func main() { fmt.Println(work()) }
