package main

import (
	"fmt"
	"log"
	"os"
)

// fmt.Println and log.Println: two static functions with one name and one parameter list, called with the same
// literal in one file.
func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stdout)
	log.SetPrefix("LOG: ")
	fmt.Println("hello")
	log.Println("hello")
}
