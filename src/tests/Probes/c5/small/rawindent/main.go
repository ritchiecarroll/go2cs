package main

import "fmt"
import "strings"

func split(s string) (string, string) { a, b, _ := strings.Cut(s, "|"); return a, b }
func join(a, b string) string         { return a + b }

var help = join(split(prefix + `usage:
    -a  all
	-b  both|
      end`))
var prefix = mk()

func mk() string { return "P " }
func main()      { fmt.Printf("%q\n", help) }
