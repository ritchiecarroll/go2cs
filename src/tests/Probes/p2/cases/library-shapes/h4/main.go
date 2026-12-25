package main

import "fmt"

func open(n int) error {
	if n < 0 {
		return fmt.Errorf("negative %d", n)
	}
	return nil
}

func try(n int) (bool, error) {
	if n != 1 {
		if err := open(n); err != nil {
			return false, err
		}
	}
	retried := false
retry:
	err := open(n - 5)
	if err != nil && !retried {
		retried = true
		n += 10
		goto retry
	}
	return retried, err
}

func main() {
	fmt.Println(try(-1))
	fmt.Println(try(1))
	fmt.Println(try(9))
}
