package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	rpb "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type echoServer interface {
	Echo(context.Context, *structpb.Struct) (*structpb.Struct, error)
}
type echo struct{}

func (echo) Echo(ctx context.Context, s *structpb.Struct) (*structpb.Struct, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := s.Fields["fail"]; v != nil {
		st, _ := status.New(codes.InvalidArgument, "bad "+v.GetStringValue()).WithDetails(wrapperspb.String("detail"))
		return nil, st.Err()
	}
	if s.Fields["slow"] != nil {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if s.Fields["panic"] != nil {
		var m map[string]int
		m["x"] = 1
	}
	grpc.SetTrailer(ctx, metadata.Pairs("t", "v"))
	s.Fields["md"] = structpb.NewStringValue(strings.Join(md["k"], ","))
	return s, nil
}

var desc = grpc.ServiceDesc{ServiceName: "t.Echo", HandlerType: (*echoServer)(nil),
	Methods: []grpc.MethodDesc{{MethodName: "Echo", Handler: func(srv any, ctx context.Context, dec func(any) error, in grpc.UnaryServerInterceptor) (any, error) {
		m := new(structpb.Struct)
		if err := dec(m); err != nil {
			return nil, err
		}
		h := func(ctx context.Context, r any) (any, error) { return srv.(echoServer).Echo(ctx, r.(*structpb.Struct)) }
		if in == nil {
			return h(ctx, m)
		}
		return in(ctx, m, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/t.Echo/Echo"}, h)
	}}},
	Streams: []grpc.StreamDesc{{StreamName: "Up", ServerStreams: true, ClientStreams: true, Handler: func(srv any, st grpc.ServerStream) error {
		n := int64(0)
		for {
			var m wrapperspb.Int64Value
			if err := st.RecvMsg(&m); err == io.EOF {
				return nil
			} else if err != nil {
				return err
			}
			n += m.Value
			if err := st.SendMsg(wrapperspb.Int64(n)); err != nil {
				return err
			}
		}
	}}}}

func main() {
	lis := bufconn.Listen(1 << 20)
	calls := 0
	s := grpc.NewServer(grpc.ChainUnaryInterceptor(func(ctx context.Context, r any, i *grpc.UnaryServerInfo, h grpc.UnaryHandler) (res any, err error) {
		calls++
		defer func() {
			if p := recover(); p != nil {
				err = status.Errorf(codes.Internal, "recovered: %v", p)
			}
		}()
		return h(ctx, r)
	}))
	s.RegisterService(&desc, echo{})
	hs := health.NewServer()
	healthpb.RegisterHealthServer(s, hs)
	hs.SetServingStatus("a", healthpb.HealthCheckResponse_NOT_SERVING)
	reflection.Register(s)
	go s.Serve(lis)
	cc, err := grpc.NewClient("passthrough:///b", grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	fmt.Println(err)
	ctx := metadata.AppendToOutgoingContext(context.Background(), "k", "v1", "k", "v2")
	call := func(m map[string]any, o ...grpc.CallOption) {
		in, _ := structpb.NewStruct(m)
		out := new(structpb.Struct)
		c, cancel := context.WithTimeout(ctx, 2*time.Second)
		if m["slow"] != nil {
			cancel()
			c, cancel = context.WithTimeout(ctx, 60*time.Millisecond)
		}
		defer cancel()
		var tr metadata.MD
		err := cc.Invoke(c, "/t.Echo/Echo", in, out, append(o, grpc.Trailer(&tr))...)
		st := status.Convert(err)
		fmt.Println(out.AsMap(), st.Code(), st.Message(), len(st.Details()), tr["t"])
		for _, d := range st.Details() {
			fmt.Printf("%T %v\n", d, d.(*wrapperspb.StringValue).Value)
		}
	}
	call(map[string]any{"a": 1.5, "l": []any{"x", nil, true}})
	call(map[string]any{"big": strings.Repeat("z", 5)}, grpc.UseCompressor(gzip.Name))
	call(map[string]any{"fail": "é"})
	call(map[string]any{"slow": true})
	call(map[string]any{"panic": true})
	err = cc.Invoke(ctx, "/t.Echo/None", new(structpb.Struct), new(structpb.Struct))
	fmt.Println(status.Code(err), err)
	st, err := cc.NewStream(ctx, &desc.Streams[0], "/t.Echo/Up")
	fmt.Println(err)
	for i := int64(1); i <= 300; i++ {
		if err := st.SendMsg(wrapperspb.Int64(i)); err != nil {
			fmt.Println(err)
		}
	}
	st.CloseSend()
	var last int64
	n := 0
	for {
		var m wrapperspb.Int64Value
		if err := st.RecvMsg(&m); err != nil {
			fmt.Println(err, n, last)
			break
		}
		n++
		last = m.Value
	}
	hc := healthpb.NewHealthClient(cc)
	for _, n := range []string{"", "a", "zz"} {
		r, err := hc.Check(ctx, &healthpb.HealthCheckRequest{Service: n})
		fmt.Println(r.GetStatus(), status.Code(err))
	}
	w, err := hc.Watch(ctx, &healthpb.HealthCheckRequest{Service: "a"})
	fmt.Println(err)
	r, err := w.Recv()
	fmt.Println(r.GetStatus(), err)
	hs.SetServingStatus("a", healthpb.HealthCheckResponse_SERVING)
	r, err = w.Recv()
	fmt.Println(r.GetStatus(), err)
	rc, err := rpb.NewServerReflectionClient(cc).ServerReflectionInfo(ctx)
	fmt.Println(err)
	rc.Send(&rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_ListServices{}})
	rr, err := rc.Recv()
	fmt.Println(err)
	for _, x := range rr.GetListServicesResponse().GetService() {
		fmt.Println(x.Name)
	}
	rc.CloseSend()
	fmt.Println(calls)
	cc.Close()
	s.Stop()
}
