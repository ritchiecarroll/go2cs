package sub

import "fmt"

var V = mk("sub.V", 5)

func mk(n string, v int) int { fmt.Println("init var", n); return v }

func init() { fmt.Println("init sub") }

func Get() int { return V }
