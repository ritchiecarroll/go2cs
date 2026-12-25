package main

import (
	"fmt"
	"time"

	"bf3/lib"
)

type MyInt int64

func (m MyInt) String() string { return fmt.Sprintf("my%d", int64(m)) }

func main() {
	fmt.Println(lib.Tag(MyInt(3)))
	fmt.Println(lib.Tag(time.Duration(3)))
}
