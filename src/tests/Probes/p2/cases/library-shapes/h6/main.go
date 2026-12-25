package main

import (
	"fmt"

	"example.com/probe/r"
)

type service struct {
	pool r.Client
	repo string
}

type scoped struct {
	upstream *service
	repo     string
}

func (s *scoped) hashKey(d string) string { return s.repo + d }

func (s *scoped) set(d, media string) error {
	conn := s.upstream.pool
	_, err := conn.HSet(s.hashKey(d), "mediatype", media).Result()
	return err
}

func main() { fmt.Println((&scoped{&service{pool: r.New()}, "a"}).set("b", "c")) }
