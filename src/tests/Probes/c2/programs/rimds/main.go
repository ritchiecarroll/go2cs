package main

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
)

func main() {
	c := imds.New(imds.Options{Endpoint: "http://imds.invalid"})
	fmt.Println(c != nil)
}
