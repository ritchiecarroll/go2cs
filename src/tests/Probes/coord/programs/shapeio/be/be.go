package be

import (
	"context"
	"io"
	"time"
)

type Backend interface {
	Name() string
	Load(fn func(rd io.Reader) error) error
	Run(ctx context.Context, fn func(ctx context.Context, d time.Duration) error) error
	All() map[string]io.Reader
}
