package main

import (
	"bytes"
	"fmt"
	"io"

	apiio "AdapterStructSideCollision/api/io"
	show "AdapterStructSideCollision/api/show"
	showv2 "AdapterStructSideCollision/api/v2/show"
	pbytes "AdapterStructSideCollision/proto/bytes"
	pb "AdapterStructSideCollision/proto/pb"
	pbv2 "AdapterStructSideCollision/proto/v2/pb"
)

// Two packages share a package NAME and declare the same type names, and this package converts each
// one's type to an interface whose package ALSO shares its name with the other's. Both adapter axes
// collide, so the package prefix separates neither side:
//
//   - POINTER: each pb's Identity_Uid to that pb's own isIdentity_IdentityOneof composes
//     pb_Identity_Uidжpb_isIdentity_IdentityOneof twice. github.com/google/s2a-go's root package is
//     the real case (v1 and v2 common_go_proto), reached from google.golang.org/grpc/credentials/google.
//   - VALUE: each pb's Kind to a Shower of a package named show composes pb_Kindᴠshow_Shower twice.
//
// Each colliding side takes the shortest namespace suffix that tells its members apart
// (proto_pb_ against v2_pb_, api_show_ against v2_show_).

func v1Identity(uid string) *pb.Identity {
	return &pb.Identity{IdentityOneof: &pb.Identity_Uid{Uid: uid}}
}

func v2Identity(uid string) *pbv2.Identity {
	return &pbv2.Identity{IdentityOneof: &pbv2.Identity_Uid{Uid: uid}}
}

// One of the two packages of one name is the standard library's, whose namespace is the root itself: the
// struct side is go_bytes_ against proto_bytes_, and the interface side go_io_ against api_io_.

func standard(text string) io.Reader {
	return bytes.NewReader([]byte(text))
}

func own(left int) io.Reader {
	return &pbytes.Reader{Left: left}
}

func standardAsOwn(text string) apiio.Reader {
	return bytes.NewReader([]byte(text))
}

func ownAsOwn(left int) apiio.Reader {
	return &pbytes.Reader{Left: left}
}

func read(r apiio.Reader) string {
	p := make([]byte, 4)
	n, err := r.Read(p)

	return fmt.Sprint(n, " ", err, " ", string(p[:n]))
}

func main() {
	// The POINTER form.
	fmt.Println(v1Identity("alpha").Describe())
	fmt.Println(v2Identity("beta").Describe())

	// The VALUE form.
	var s1 show.Shower = pb.Kind(1)
	var s2 showv2.Shower = pbv2.Kind(2)
	fmt.Println(s1.Show())
	fmt.Println(s2.Show())

	// Each adapter reaches its own generation's method.
	fmt.Println(s1.Show() != s2.Show())

	// The standard library's side.
	fmt.Println(read(standard("abc")), read(own(2)))
	fmt.Println(read(standardAsOwn("defgh")), read(ownAsOwn(9)))
	fmt.Printf("%T %T\n", standard(""), own(0))
}
