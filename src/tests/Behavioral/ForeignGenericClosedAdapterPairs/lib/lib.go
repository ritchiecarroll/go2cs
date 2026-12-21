package lib

// Aggregation is a marker interface whose one method mentions no type parameter, so every instantiation of Hist
// satisfies it the same way (the go.opentelemetry.io/otel/sdk/metric/metricdata Aggregation shape).
type Aggregation interface{ privateAggregation() }

type Hist[N int64 | float64] struct{ Count N }

func (Hist[N]) privateAggregation() {}

func (h Hist[N]) Total() N { return h.Count }

// Stream is a two-argument generic with a generic interface over both arguments (Bidi) and one over its second
// argument only (Receiver), the google.golang.org/grpc GenericClientStream shape.
type Stream[Req, Res any] struct {
	sent []Req
	next Res
}

func (s *Stream[Req, Res]) Send(r Req) { s.sent = append(s.sent, r) }

func (s *Stream[Req, Res]) Recv() Res { return s.next }

func (s *Stream[Req, Res]) Sent() int { return len(s.sent) }

type Bidi[Req, Res any] interface {
	Send(Req)
	Recv() Res
}

type Receiver[Res any] interface{ Recv() Res }

// Kind reports which instantiation an Aggregation holds.
func Kind(a Aggregation) string {
	switch a.(type) {
	case Hist[int64]:
		return "int64"
	case Hist[float64]:
		return "float64"
	}
	return "other"
}

// Closer is reached by PROMOTION: Pipe embeds it, so Duplex's and Tail's Close is promoted from the embedded
// interface field (the google.golang.org/grpc GenericClientStream shape, which embeds ClientStream).
type Closer interface{ Close() string }

type Duplex[Req, Res any] interface {
	Send(Req)
	Recv() Res
	Closer
}

type Tail[Res any] interface {
	Recv() Res
	Closer
}

type Pipe[Req, Res any] struct {
	Closer
	sent []Req
	next Res
}

func (p *Pipe[Req, Res]) Send(r Req) { p.sent = append(p.sent, r) }

func (p *Pipe[Req, Res]) Recv() Res { return p.next }

func (p *Pipe[Req, Res]) Sent() int { return len(p.sent) }

// Named's only method is promoted too, by value: the non-generic twin.
type Named interface{ Name() string }

type Labeled[N int64 | float64] struct {
	Named
	V N
}
