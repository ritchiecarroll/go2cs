package main

import (
	"errors"
	"fmt"
)

func main() {
	v := struct{ I interface{ Error() string } }{errors.New("x")}
	fmt.Println(v.I.Error())
}
