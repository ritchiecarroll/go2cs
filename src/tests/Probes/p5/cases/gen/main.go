package main

import (
	"fmt"

	"google.golang.org/genproto/googleapis/longrunning"
)

func main() {
	fmt.Println(longrunning.ListOperationsRequest{Name: "x"}.Name)
}
