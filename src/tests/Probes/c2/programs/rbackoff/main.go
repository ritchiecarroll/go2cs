package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cenkalti/backoff/v5"
)

type answer struct{ n int }

func main() {
	tries := 0
	a, err := backoff.Retry(context.Background(), func() (*answer, error) {
		tries++
		if tries < 3 {
			return nil, errors.New("not yet")
		}
		return &answer{tries}, nil
	}, backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)))
	fmt.Println(a.n, err)
}
