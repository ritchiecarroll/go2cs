// A deferred func literal that has a result.
package main

import "fmt"

func main() {
	defer func() int { fmt.Println("deferred"); return 1 + 2 }()
	fmt.Println("body")
}
