package main

import "fmt"

type TSink[T any] interface{ Recv(T) }
type sinkImpl struct{ n int }

func (s *sinkImpl) Recv(v any) { s.n++; fmt.Println(v) }
func tpRecv2[S TSink[any]](s S, item any) { s.Recv(item) }

func main() { si := &sinkImpl{}; tpRecv2(si, 1); fmt.Println(si.n) }
