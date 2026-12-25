package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	jsoniter "github.com/json-iterator/go"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type level float64
type name string
type item struct {
	N     name               `json:"n"`
	L     level              `json:"l"`
	Any   any                `json:"any"`
	M     map[name]level     `json:"m"`
	S     []level            `json:"s"`
	P     *level             `json:"p,omitempty"`
	I     interface{ X() int } `json:"-"`
	T     time.Duration      `json:"t"`
	Inner struct{ A, B int32 } `json:"inner"`
}

func compact(s string) string { return strings.Join(strings.Fields(s), " ") }

func main() {
	st, err := structpb.NewStruct(map[string]any{"a": 1.5, "b": "x", "c": []any{true, nil, 3.0}, "d": map[string]any{"e": -200.25}})
	fmt.Println(err, st.AsMap())
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(st)
	fmt.Printf("%x %v\n", b, err)
	var back structpb.Struct
	fmt.Println(proto.Unmarshal(b, &back), proto.Equal(st, &back), back.Fields["d"].GetStructValue().Fields["e"].GetNumberValue())
	js, err := protojson.Marshal(st)
	var v any
	json.Unmarshal(js, &v)
	fmt.Println(v, err)

	d := durationpb.New(1500 * time.Millisecond)
	a, err := anypb.New(d)
	fmt.Println(a.TypeUrl, len(a.Value), err)
	m, err := a.UnmarshalNew()
	fmt.Println(m.(*durationpb.Duration).AsDuration(), err)
	ts := timestamppb.New(time.Unix(1700000000, 5).UTC())
	fmt.Println(ts.AsTime(), compact(prototext.Format(ts)))
	js, err = protojson.Marshal(a)
	fmt.Println(strings.ReplaceAll(string(js), " ", ""), err)

	f := &descriptorpb.FileDescriptorProto{Name: proto.String("f.proto"), Package: proto.String("p"), Dependency: []string{"x", "y"},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("M"), Field: []*descriptorpb.FieldDescriptorProto{{
			Name: proto.String("id"), Number: proto.Int32(300), Type: descriptorpb.FieldDescriptorProto_TYPE_INT64.Enum(), Label: descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()}}}},
		Options: &descriptorpb.FileOptions{JavaPackage: proto.String("jp"), Deprecated: proto.Bool(true)}}
	c := proto.Clone(f).(*descriptorpb.FileDescriptorProto)
	c.MessageType[0].Field[0].Number = proto.Int32(301)
	fmt.Println(proto.Equal(f, c), f.MessageType[0].Field[0].GetNumber(), c.MessageType[0].Field[0].GetNumber(), proto.Size(f))
	proto.Merge(f, c)
	fmt.Println(len(f.MessageType), f.Dependency, compact(prototext.Format(f)))
	r := f.ProtoReflect()
	n := 0
	r.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool { n += int(fd.Number()); return true })
	fmt.Println(n)
	r.Set(r.Descriptor().Fields().ByName("name"), protoreflect.ValueOfString("g.proto"))
	r.Mutable(r.Descriptor().Fields().ByName("dependency")).List().Append(protoreflect.ValueOfString("z"))
	fmt.Println(f.GetName(), f.Dependency)
	fmt.Println(compact(prototext.Format(wrapperspb.Double(300.5))), wrapperspb.UInt64(1<<40).GetValue(), fieldmaskpb.Union(&fieldmaskpb.FieldMask{Paths: []string{"a.b"}}, &fieldmaskpb.FieldMask{Paths: []string{"a"}}).Paths)

	cfg := jsoniter.ConfigCompatibleWithStandardLibrary
	p := level(1e3)
	it := item{N: "q", L: 256.5, Any: level(777.25), M: map[name]level{"k": 300, "j": -1.5}, S: []level{0, 128, 1e9}, P: &p, T: 99}
	it.Inner.B = 7
	o, err := cfg.Marshal(it)
	s, _ := json.Marshal(it)
	fmt.Println(string(o), err, string(o) == string(s))
	var in item
	in.Any = level(1)
	fmt.Println(cfg.Unmarshal(o, &in), in.N, in.L, in.Any, in.M, in.S, *in.P, in.T, in.Inner)
	it.Any = map[string]any{"x": []any{level(200), name("w"), int8(-3), &p}}
	o, err = cfg.Marshal([]any{it.Any, it.S, name("z"), level(129)})
	fmt.Println(string(o), err)
	fmt.Println(cfg.Get(o, 0, "x", 0).ToFloat64(), cfg.Get(o, 3).ToInt())
}
