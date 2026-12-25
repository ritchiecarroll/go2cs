package main

import (
	"context"
	"fmt"
)

type Repository interface {
	Name() string
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
	All() map[string]func(context.Context) error
}
type Service[R Repository] struct{ repo R }

func (s *Service[R]) Run(ctx context.Context) error {
	return s.repo.WithTx(ctx, func(ctx context.Context) error { fmt.Println("in", s.repo.Name(), len(s.repo.All())); return nil })
}

type memory struct{ n int }

func (m *memory) Name() string { return fmt.Sprint("memory ", m.n) }
func (m *memory) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.n++
	return fn(ctx)
}
func (m *memory) All() map[string]func(context.Context) error {
	return map[string]func(context.Context) error{"a": nil}
}

func main() {
	s := &Service[*memory]{repo: &memory{}}
	fmt.Println(s.Run(context.Background()))
}
