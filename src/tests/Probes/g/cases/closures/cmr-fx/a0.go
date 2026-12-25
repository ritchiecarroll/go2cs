package main

type Stack []int

func (s *Stack) Push(x int) { *s = append(*s, x) }

func (s Stack) Recv0() int { f := s.Push; f(4); return len(s) }

func local0() int { var s Stack; f := s.Push; f(1); return len(s) }

func param0(s Stack) int { f := s.Push; f(2); return len(s) }

func result0() (s Stack) { f := s.Push; f(3); return }

func main() { println(local0(), param0(nil), len(result0()), Stack{}.Recv0()) }
