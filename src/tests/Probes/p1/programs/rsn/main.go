package main

import (
	"fmt"
	"reflect"

	pb "go.etcd.io/raft/v3/raftpb"
	"google.golang.org/protobuf/proto"
)

func show(n string, a, b any) {
	x, y := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	fmt.Println(n, reflect.DeepEqual(a, b))
	for i := range x.NumField() {
		f, g := x.Field(i), y.Field(i)
		if f.Kind() == reflect.Pointer || f.Kind() == reflect.Slice {
			fmt.Println(" ", x.Type().Field(i).Name, f.IsNil(), g.IsNil())
		}
		if f.Kind() == reflect.Struct {
			p, q := f.FieldByName("atomicMessageInfo"), g.FieldByName("atomicMessageInfo")
			fmt.Println(" ", x.Type().Field(i).Name, p.IsNil(), q.IsNil(), p.Pointer() == q.Pointer())
		}
	}
}

func main() {
	s := &pb.Snapshot{Metadata: &pb.SnapshotMetadata{Index: new(uint64(4)), Term: new(uint64(1))}}
	c := proto.Clone(s).(*pb.Snapshot)
	show("snapshot", s, c)
	show("metadata", s.Metadata, c.Metadata)
	fmt.Println(proto.Equal(s, c))
}
