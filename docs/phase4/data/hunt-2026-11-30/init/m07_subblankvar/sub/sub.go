package sub

import "fmt"

var _ = mk("sub.blank")

func mk(n string) int { fmt.Println("init var", n); return 0 }

func Hello() { fmt.Println("hello from sub") }
