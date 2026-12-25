package main

import (
	"context"
	"fmt"
)

type Repository interface {
	Name() string
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service[R Repository] struct{ repo R }

func (s *Service[R]) Do(ctx context.Context) error {
	return s.repo.WithTx(ctx, func(ctx context.Context) error { fmt.Println("in", s.repo.Name()); return ctx.Err() })
}

type memory struct{ n int }

func (m *memory) Name() string { return "memory" }
func (m *memory) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.n++
	return fn(ctx)
}

func main() {
	m := &memory{}
	s := &Service[*memory]{repo: m}
	fmt.Println(s.Do(context.Background()), m.n)
}
