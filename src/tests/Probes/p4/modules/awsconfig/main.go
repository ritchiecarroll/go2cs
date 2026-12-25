package main

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/config"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion("eu-west-1"),
		config.WithSharedConfigFiles([]string{}), config.WithSharedCredentialsFiles([]string{}))
	fmt.Println("RESULT", cfg.Region, err, cfg.RetryMaxAttempts)
}
