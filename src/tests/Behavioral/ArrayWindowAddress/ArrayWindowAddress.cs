namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct Buf /*[2]nint*/;

partial struct Words /*[2]uint32*/;

partial struct rec {
    internal int32 a;
    internal int32 b;
}

internal static uintptr number(@unsafe.Pointer p) { return (uintptr)p; }

internal static void addresses() {
    var s = slice<nint>([10, 20, 30, 40]);
    var w = Ꮡ(array<nint>.Alias(s[1..], 2));
    fmt.Println("read", ~w.Reinterpret<array<nint>, nint>());
    var n = (uintptr)w;
    var evalᴛ1 = n == (uintptr)Ꮡ(s, 1);
    var evalᴛ2 = number(@unsafe.Pointer.FromPinnedBox(w));
    var evalᴛ3 = number(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)));
    fmt.Println("number", ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)n), evalᴛ1, evalᴛ2 - evalᴛ3);
    (@unsafe.Pointer.To<nint>((@unsafe.Pointer)n)).Value = 99;
    fmt.Println("store", s, w.Value);

    var e = array<nint>.AliasPointer(Ꮡ(s, 2), 2);
    var en = (uintptr)e;
    (@unsafe.Pointer.To<nint>((@unsafe.Pointer)(en + /* unsafe.Sizeof(s[0]) */ (uintptr)8))).Value = 44;
    fmt.Println("element source", ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)en), s);
}

internal static void defined() {
    var d = slice<nint>([1, 2, 3, 4]);
    var b = Ꮡ((Buf)array<nint>.Alias(d[2..], 2));
    fmt.Println("defined", ~b.Reinterpret<Buf, nint>(), b.at<nint>(1) == Ꮡ(d, 3), b.at<nint>(0) == Ꮡ(d, 0));
    (b.Reinterpret<Buf, nint>()).Value = 33;
    var n = (uintptr)b;
    @unsafe.Pointer.ElementRef<nint>((@unsafe.Pointer)n, 1, 2) = 44;
    fmt.Println("defined store", d, b.Value);
}

internal static void windows() {
    var f = slice<nint>([10, 20, 30, 40, 50]);
    var p0 = Ꮡ(array<nint>.Alias(f, 4));
    var u0 = (uintptr)p0;
    var p1 = Ꮡ(array<nint>.Alias(f[1..], 4));
    var u1 = (uintptr)p1;
    fmt.Println("two windows", @unsafe.Pointer.ElementRef<nint>((@unsafe.Pointer)u0, 0, 4), @unsafe.Pointer.ElementRef<nint>((@unsafe.Pointer)u1, 0, 4), u1 - u0);
    runtime.KeepAlive(p0.OrTypedNil(4L));
    runtime.KeepAlive(p1.OrTypedNil(4L));

    p1.Assign(array<nint>([1, 2, 3, 4]));
    fmt.Println("whole", f, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)u1));
}

internal static void views() {
    var bs = slice<byte>([1, 1, 1, 1, 2, 2, 2, 2]);
    var bw = Ꮡ(array<byte>.Alias(bs[4..], 4));
    fmt.Println("pun", ~bw.Reinterpret<array<byte>, uint32>());
    (bw.Reinterpret<array<byte>, uint32>()).Value = 0;
    (@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(bw), 3))).Value = 7;
    fmt.Println("pun store", bs);

    var rs = slice<rec>([new(1, 2), new(3, 4), new(5, 6)]);
    var rw = Ꮡ(array<rec>.Alias(rs[1..], 2));
    fmt.Println("struct", (rw.Reinterpret<array<rec>, rec>()).Value.b, ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(rw), 4)));

    var us = slice<uint32>([1, 2, 3, 4]);
    var uw = Ꮡ((Words)array<uint32>.Alias(us[2..], 2));
    var v = @unsafe.Pointer.ToArray<uint16>(@unsafe.Pointer.FromPinnedBox(uw), 4);
    v.ElementRef(0) = 5;
    var vs = @unsafe.Pointer.View<uint16>(@unsafe.Pointer.FromPinnedBox(uw), 0, 4, 4, 1048576);
    vs[2] = 6;
    fmt.Println("view", us, len(vs), cap(vs));
}

internal static void moved() {
    var big = new slice<nint>(1000);
    big[600] = 5;
    var w = Ꮡ(array<nint>.Alias(big[600..], 4));
    var n = (uintptr)w;
    for (nint i = 0; i < 3; i++) {
        _ = new slice<byte>((1 << 20));
        runtime.GC();
    }
    (@unsafe.Pointer.To<nint>((@unsafe.Pointer)n)).Value += 1;
    fmt.Println("after a collection", big[600], w.Value[0], big[0]);
}

internal static void elements() {
    var us = slice<uint32>([1, 2, 3, 4]);
    var uw = Ꮡ((Words)array<uint32>.Alias(us[2..], 2));
    @unsafe.Slice(uw.at<uint32>(1), 1)[0] = 44;
    fmt.Println("slice of an element", us);
}

internal static void main() {
    addresses();
    defined();
    windows();
    views();
    moved();
    elements();
}

} // end main_package
