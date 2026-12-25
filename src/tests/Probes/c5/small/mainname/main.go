package main

import "fmt"
import "os"

func Main() int { fmt.Println("in Main", len(os.Args)); return 0 }
func main()     { Main() }
