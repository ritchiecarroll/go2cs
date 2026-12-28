// The sample program for github.com/joho/godotenv v1.5.1: quotes, comments and expansion, and a map written back.
package main

import (
	"fmt"

	"github.com/joho/godotenv"
)

func main() {
	m, err := godotenv.Unmarshal("A=1\n# a comment\nexport B='two words' # after\nC=\"x\\ny\"\nD=${A}-${B}\n")
	fmt.Println(len(m), m["A"], m["B"], m["D"], err)
	fmt.Printf("%q\n", m["C"])
	out, err := godotenv.Marshal(m)
	fmt.Println(out, err)
	_, err = godotenv.Unmarshal("no equals sign")
	fmt.Println(err)
}
