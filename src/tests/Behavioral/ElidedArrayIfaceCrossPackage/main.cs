namespace go;

using fmt = fmt_package;
using proto = ElidedArrayIfaceCrossPackage.proto_package;
using ElidedArrayIfaceCrossPackage;

partial class main_package {

partial interface Type {
    nint Protocol();
}

partial struct local /*num:nint*/;

internal static nint Protocol(this ref local l) { return (nint)(l); }

partial struct holder {
    internal array<Type> arr = new(1);
}

internal static partial void main() {
    ref var l = ref heap<local>((local)3, out var Ꮡl);

    var keys = GoReflect.WithMapKeyDims(new map<array<Type>, nint>{[array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)])] = 1, [array<Type>([new localжType(Ꮡl)])] = 2}, 1);
    fmt.Println("key:", len(keys), keys[array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)])], keys[array<Type>([new localжType(Ꮡl)])], keys[array<Type>([new proto_ICMPTypeᴠType(proto.TypeReply)])]);

    var vals = GoReflect.WithMapElemDims(new map<nint, array<Type>>{[1] = array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)]), [2] = array<Type>([new localжType(Ꮡl)])}, 1);
    fmt.Println("value:", vals[1, () => new array<Type>(1)][0].Protocol(), vals[2, () => new array<Type>(1)][0].Protocol());

    var elems = GoReflect.WithElemDims(new array<Type>[]{array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)]), array<Type>([new localжType(Ꮡl)])}.slice(), 1);
    fmt.Println("element:", len(elems), elems[0][0].Protocol(), elems[1][0].Protocol());

    var pairs = GoReflect.WithElemDims(new array<Type>[]{array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho), new localжType(Ꮡl)]), array<Type>([new localжType(Ꮡl), new proto_ICMPTypeᴠType(proto.TypeReply)])}.slice(), 2);
    fmt.Println("nested:", pairs[0][0].Protocol(), pairs[0][1].Protocol(), pairs[1][0].Protocol(), pairs[1][1].Protocol());

    var rows = slice<slice<Type>>([[new proto_ICMPTypeᴠType(proto.TypeEcho), new localжType(Ꮡl)]]);
    fmt.Println("slice:", len(rows[0]), rows[0][0].Protocol(), rows[0][1].Protocol());

    var grid = new array<Type>[]{array<Type>([new proto_ICMPTypeᴠType(proto.TypeReply)]), array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)])}.array();
    fmt.Println("grid:", grid[0][0].Protocol(), grid[1][0].Protocol());

    var held = slice<holder>([new(arr: array<Type>([new proto_ICMPTypeᴠType(proto.TypeEcho)])), new(arr: array<Type>([new localжType(Ꮡl)]))]);
    fmt.Println("field:", held[0].arr[0].Protocol(), held[1].arr[0].Protocol());

    foreach (var (_, vᴛ1) in range(elems)) {
        var e = vᴛ1.Clone();

        switch (e[0].type()) {
        case proto.ICMPType v: {
            fmt.Println("dynamic: proto.ICMPType", (nint)v);
            break;
        }
        case ж<local> v: {
            fmt.Println("dynamic: *local", (nint)(v.Value), v == Ꮡl);
            break;
        }}
    }
    l = 5;
    fmt.Println("alias:", vals[2, () => new array<Type>(1)][0].Protocol(), elems[1][0].Protocol(), pairs[0][1].Protocol());
}

} // end main_package
