package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func flat(s string) string { return strings.Join(strings.Fields(s), "") }

func main() {
	ts := timestamppb.New(time.Date(2027, 1, 1, 12, 0, 0, 5, time.UTC))
	b, err := proto.Marshal(ts)
	fmt.Printf("%x %v\n", b, err)
	var back timestamppb.Timestamp
	fmt.Println(proto.Unmarshal(b, &back), back.AsTime(), proto.Equal(ts, &back), back.IsValid())
	s, err := structpb.NewStruct(map[string]any{"a": 1.5, "b": []any{"x", nil, true}, "c": map[string]any{"d": "e"}})
	j, _ := protojson.Marshal(s)
	fmt.Println(flat(string(j)), err)
	var s2 structpb.Struct
	fmt.Println(protojson.Unmarshal([]byte(`{"k":[1,{"z":null}]}`), &s2), s2.AsMap())
	fmt.Println(protojson.Unmarshal([]byte(`{"k":`), &s2) != nil)
	a, err := anypb.New(durationpb.New(90 * time.Second))
	fmt.Println(a.TypeUrl, a.MessageIs(&durationpb.Duration{}), err)
	m, err := a.UnmarshalNew()
	fmt.Println(m.(*durationpb.Duration).AsDuration(), err)
	j, _ = protojson.Marshal(a)
	fmt.Println(flat(string(j)))
	w := wrapperspb.String("hello")
	c := proto.Clone(w).(*wrapperspb.StringValue)
	c.Value = "changed"
	proto.Merge(w, &wrapperspb.StringValue{Value: "merged"})
	fmt.Println(w.GetValue(), c.Value, proto.Size(w), flat(prototext.Format(w)))
	fm, err := fieldmaskpb.New(ts, "seconds")
	fmt.Println(fm.Paths, err, fm.IsValid(ts))

	fd := &descriptorpb.FileDescriptorProto{Name: proto.String("shop.proto"), Package: proto.String("shop"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Book"), Field: []*descriptorpb.FieldDescriptorProto{
			{Name: proto.String("title"), JsonName: proto.String("title"), Number: proto.Int32(1), Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()},
			{Name: proto.String("pages"), JsonName: proto.String("pages"), Number: proto.Int32(2), Type: descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(), Label: descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()},
			{Name: proto.String("kind"), JsonName: proto.String("kind"), Number: proto.Int32(3), Type: descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(), TypeName: proto.String(".shop.Kind"), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()},
		}}}, EnumType: []*descriptorpb.EnumDescriptorProto{{Name: proto.String("Kind"), Value: []*descriptorpb.EnumValueDescriptorProto{{Name: proto.String("NONE"), Number: proto.Int32(0)}, {Name: proto.String("PAPER"), Number: proto.Int32(1)}}}}}
	file, err := protodesc.NewFile(fd, protoregistry.GlobalFiles)
	fmt.Println(err, file.Path(), file.Messages().Len())
	md := file.Messages().ByName("Book")
	d := dynamicpb.NewMessage(md)
	d.Set(md.Fields().ByName("title"), protoreflect.ValueOfString("Dune"))
	l := d.Mutable(md.Fields().ByName("pages")).List()
	l.Append(protoreflect.ValueOfInt32(412))
	l.Append(protoreflect.ValueOfInt32(-1))
	d.Set(md.Fields().ByName("kind"), protoreflect.ValueOfEnum(1))
	b, err = proto.MarshalOptions{Deterministic: true}.Marshal(d)
	fmt.Printf("%x %v\n", b, err)
	j, _ = protojson.Marshal(d)
	fmt.Println(flat(string(j)))
	var names []string
	d.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		names = append(names, fmt.Sprint(f.FullName(), "=", f.Kind(), " ", f.Cardinality()))
		return true
	})
	sort.Strings(names)
	fmt.Println(names)
	num, typ, n := protowire.ConsumeTag(b)
	v, k := protowire.ConsumeString(b[n:])
	fmt.Println(num, typ, v, k)
	mt, err := protoregistry.GlobalTypes.FindMessageByName("google.protobuf.Timestamp")
	fmt.Println(mt.Descriptor().FullName(), err, mt.Descriptor().Fields().Get(0).Name())
	fmt.Println(proto.Unmarshal([]byte{0xff}, d) != nil, ts.ProtoReflect().Descriptor().ParentFile().Path())
}
