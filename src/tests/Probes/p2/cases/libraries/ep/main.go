package main

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws/endpoints"
)

func main() {
	r, err := endpoints.DefaultResolver().EndpointFor("ec2", "eu-west-1")
	fmt.Println(r.URL, r.SigningRegion, err, len(endpoints.DefaultPartitions()))
}
