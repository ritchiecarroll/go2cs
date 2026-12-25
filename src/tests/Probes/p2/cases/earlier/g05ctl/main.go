package main

type Sink interface{ Put(item any) }
type TSink[T any] interface{ Put(item T) }
type sinkImpl struct{ got []any }

func (s *sinkImpl) Put(item any) { s.got = append(s.got, item) }

func tpRecv[S Sink](s S)                     { s.Put("x") }
func tpRecv2[S TSink[any]](s S)              { s.Put("y") }
func tpRecv3[T any, S TSink[T]](s S, v T)    { s.Put(v) }
func tpRecv4[S interface{ TSink[int] }](s S) {}

type intSink struct{}

func (*intSink) Put(int) {}

func main() {
	si := &sinkImpl{}
	tpRecv(si)
	tpRecv2(si)
	tpRecv3[any](si, "z")
	tpRecv4(&intSink{})
	var ts TSink[any] = si
	tpRecv2(ts)
}
