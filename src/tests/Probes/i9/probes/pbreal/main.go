package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime/debug"
	"strings"
	"unsafe"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.Split(fmt.Sprint(r), "\n")[0])
			if os.Getenv("STACK") != "" {
				debug.PrintStack()
			}
		}
	}()
	fmt.Println(name, f())
}

func names(f *descriptorpb.FileDescriptorProto) string {
	s := f.GetName() + fmt.Sprint(f.Dependency)
	for _, m := range f.MessageType {
		s += " " + m.GetName()
		for _, x := range m.Field {
			s += "." + x.GetName()
		}
	}
	return s
}

type ifaceWords struct{ typ, data unsafe.Pointer }

// fields reads every field of the message at base + its reflect offset, as protobuf's pointer.Apply and Elem do.
func fields(tag string, base unsafe.Pointer, t reflect.Type) {
	for i := range t.NumField() {
		f := t.Field(i)
		name := fmt.Sprint(tag, " ", t.Name(), ".", f.Name, " ", f.Type.Kind(), " +", f.Offset)
		switch f.Type.Kind() {
		case reflect.Pointer:
			try(name, func() any { return *(*unsafe.Pointer)(unsafe.Add(base, f.Offset)) == nil })
		case reflect.Int32:
			try(name, func() any { return *(*int32)(unsafe.Add(base, f.Offset)) })
		case reflect.Struct:
			for j := range f.Type.NumField() {
				g := f.Type.Field(j)
				fmt.Println(name, g.Name, g.Type, g.Offset, g.Type.Size())
			}
		}
	}
}

func main() {
	for _, m := range []proto.Message{&descriptorpb.FileDescriptorProto{Name: proto.String("f")}, &descriptorpb.DescriptorProto{}, &descriptorpb.FieldDescriptorProto{}, &descriptorpb.FileOptions{}} {
		v := reflect.ValueOf(m)
		fields("value", v.UnsafePointer(), v.Type().Elem())
		fields("iface", (*ifaceWords)(unsafe.Pointer(&m)).data, v.Type().Elem())
	}
	fd := &descriptorpb.FileDescriptorProto{Name: proto.String("f")}
	fields("direct", unsafe.Pointer(fd), reflect.TypeOf(*fd))
	flat := &descriptorpb.FileDescriptorProto{Name: proto.String("f"), Dependency: []string{"a", "b"}}
	deep := &descriptorpb.FileDescriptorProto{Name: proto.String("d"), Dependency: []string{"a"}, MessageType: []*descriptorpb.DescriptorProto{
		{Name: proto.String("M1"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("x")}, {Name: proto.String("y")}}},
		{Name: proto.String("M2")},
	}}
	det := proto.MarshalOptions{Deterministic: true}
	for _, m := range []*descriptorpb.FileDescriptorProto{flat, deep} {
		tag := m.GetName()
		var b []byte
		try(tag+" size", func() any { return proto.Size(m) })
		try(tag+" marshal", func() any { var err error; b, err = det.Marshal(m); return fmt.Sprintf("%x %v", b, err) })
		try(tag+" unmarshal", func() any { var o descriptorpb.FileDescriptorProto; err := proto.Unmarshal(b, &o); return names(&o) + fmt.Sprint(" ", err) })
		try(tag+" clone", func() any { return names(proto.Clone(m).(*descriptorpb.FileDescriptorProto)) })
		try(tag+" merge", func() any { o := proto.Clone(flat).(*descriptorpb.FileDescriptorProto); proto.Merge(o, m); return names(o) })
		try(tag+" equal", func() any { return proto.Equal(m, proto.Clone(m)) })
		try(tag+" initialized", func() any { return proto.CheckInitialized(m) == nil })
	}
	// Wire bytes of `deep`, so the decode half is read even where the encode half fails.
	wire := []byte{0x0a, 1, 'd', 0x1a, 1, 'a', 0x22, 14, 0x0a, 2, 'M', '1', 0x12, 3, 0x0a, 1, 'x', 0x12, 3, 0x0a, 1, 'y', 0x22, 4, 0x0a, 2, 'M', '2'}
	try("wire unmarshal", func() any { var o descriptorpb.FileDescriptorProto; err := proto.Unmarshal(wire, &o); return names(&o) + fmt.Sprint(" ", err) })
}
