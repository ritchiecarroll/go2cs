namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using Δio = io_package;
using apiio = AdapterStructSideCollision.api.io_package;
using show = AdapterStructSideCollision.api.show_package;
using showv2 = AdapterStructSideCollision.api.v2.show_package;
using pbytes = AdapterStructSideCollision.proto.bytes_package;
using pb = AdapterStructSideCollision.proto.pb_package;
using pbv2 = AdapterStructSideCollision.proto.v2.pb_package;
using AdapterStructSideCollision.api;
using AdapterStructSideCollision.api.v2;
using AdapterStructSideCollision.proto;
using AdapterStructSideCollision.proto.v2;

partial class main_package {

internal static ж<pb.Identity> v1Identity(@string uid) {
    return Ꮡ(new pb.Identity(IdentityOneof: new proto_pb_Identity_Uidжproto_pb_isIdentity_IdentityOneof(Ꮡ(new pb.Identity_Uid(Uid: uid)))));
}

internal static ж<pbv2.Identity> v2Identity(@string uid) {
    return Ꮡ(new pbv2.Identity(IdentityOneof: new v2_pb_Identity_Uidжv2_pb_isIdentity_IdentityOneof(Ꮡ(new pbv2.Identity_Uid(Uid: uid)))));
}

internal static Δio.Reader standard(@string text) {
    return new go_bytes_Readerжgo_io_Reader(bytes.NewReader(slice<byte>(text)));
}

internal static Δio.Reader own(nint left) {
    return new proto_bytes_Readerжgo_io_Reader(Ꮡ(new pbytes.Reader(Left: left)));
}

internal static apiio.Reader standardAsOwn(@string text) {
    return new go_bytes_Readerжapi_io_Reader(bytes.NewReader(slice<byte>(text)));
}

internal static apiio.Reader ownAsOwn(nint left) {
    return new proto_bytes_Readerжapi_io_Reader(Ꮡ(new pbytes.Reader(Left: left)));
}

internal static partial @string read(apiio.Reader r) {
    var p = new slice<byte>(4);
    var (n, err) = r.Read(p);

    return fmt.Sprint(n, " ", err, " ", (@string)(p.slice(0, n)));
}

internal static partial void main() {
    fmt.Println(v1Identity("alpha").Describe());
    fmt.Println(v2Identity("beta").Describe());

    show.Shower s1 = new proto_pb_Kindᴠapi_show_Shower(((pb.Kind)1));
    showv2.Shower s2 = new v2_pb_Kindᴠv2_show_Shower(((pbv2.Kind)2));
    fmt.Println(s1.Show());
    fmt.Println(s2.Show());

    fmt.Println(s1.Show() != s2.Show());

    fmt.Println(read(io_ReaderᴠReader.ᐧFrom(standard("abc"))), read(io_ReaderᴠReader.ᐧFrom(own(2))));
    fmt.Println(read(standardAsOwn("defgh")), read(ownAsOwn(9)));
    fmt.Printf("%T %T\n"u8, standard(""), own(0));
}

} // end main_package
