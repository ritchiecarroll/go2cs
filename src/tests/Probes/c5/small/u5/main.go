package main

import (
	"context"
	"fmt"
)

type Perm struct{ N int }
type Service struct{}

func addOptions[T any](s string, opts *T) (string, error) {
	if opts == nil {
		return s, nil
	}
	return fmt.Sprint(s, *opts), nil
}

func (s *Service) Check(ctx context.Context, owner, ref, dev string) (*Perm, string, error) {
	u := fmt.Sprintf("repos/%v", owner)

	u, err := addOptions(u, &struct {
		Ref              string `url:"ref"`
		DevcontainerPath string `url:"devcontainer_path"`
	}{
		Ref:              ref,
		DevcontainerPath: dev,
	})
	if err != nil {
		return nil, "", err
	}
	return new(Perm), u, nil
}

func main() { fmt.Println((&Service{}).Check(context.Background(), "a", "b", "c")) }
