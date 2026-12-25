// Another package's struct embeds its own unexported interface.
package main

import (
	"fmt"
	"m8/lib"
)

type S struct{ lib.Bh }
type SP struct{ *lib.Bh }

func main() {
	s := S{lib.NewBh()}
	fmt.Println("01", s.Hid(), lib.UseHid(s))
	_, ok := any(s).(interface{ Hid() string })
	fmt.Println("02", ok)
	bh := lib.NewBh()
	sp := SP{&bh}
	fmt.Println("03", sp.Hid(), lib.UseHid(sp))
}
