package main

import "fmt"

const magic = "PK\xfe\xff"

func main() {
	fmt.Println(len(magic), magic[1:3] == "K\xfe")
	fmt.Println(magic[1:3])
}
