package main

import (
	"fmt"
	"time"

	"bf2/lib"
)

type MyInt int

func (m MyInt) String() string     { return fmt.Sprintf("my%d", int(m)) }
func (m MyInt) Equal(o MyInt) bool { return m%2 == o%2 }

func main() {
	fmt.Println(lib.Join(time.Second), lib.Join(lib.ID(1)), lib.Join(MyInt(1)))
	fmt.Println(lib.Strings(MyInt(1)), lib.Strings(lib.ID(1)), lib.Count(MyInt(1), MyInt(1)), lib.IndexEq([]MyInt{1, 2}, 4))
	fmt.Println(lib.Strings(time.Second))
	fmt.Println(lib.Count(time.Second, time.Minute))
	fmt.Println(lib.Count(lib.ID(1), lib.ID(1)))
	fmt.Println(lib.IndexEq([]lib.ID{1, 2}, 12))
}
