namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

/*linkname*/ internal static partial void typedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    reflect.GoLinknameTypedmemmove(rtype, dst, src);
}

internal static @unsafe.Pointer rtypeOf(reflect.Type t) {
    return unpackEFace(t).data;
}

partial struct T {
    public int64 A;
    public @string B;
    public slice<nint> C;
}

partial struct Outer {
    public nint N;
    public T In;
}

internal static void main() {
    @unsafe.Pointer tT = rtypeOf(reflect.TypeOf(new T()));

    ref var src = ref heap<T>(new T(1, "x", [3]), out var Ꮡsrc);
    ref var dst = ref heap(new T(), out var Ꮡdst);
    typedmemmove(tT, @unsafe.Pointer.FromPinnedBox(Ꮡdst), @unsafe.Pointer.FromPinnedBox(Ꮡsrc));
    fmt.Println("1 struct copy:", dst.A, dst.B, dst.C);

    src.B = "changed";
    fmt.Println("2 the copy is a value:", dst.B);

    ref var n = ref heap<int64>(out var Ꮡn);
    n = (int64)7;
    ref var m = ref heap<int64>(out var Ꮡm);
    m = (int64)0;
    typedmemmove(rtypeOf(reflect.TypeOf(n)), @unsafe.Pointer.FromPinnedBox(Ꮡm), @unsafe.Pointer.FromPinnedBox(Ꮡn));
    fmt.Println("3 int64 copy:", m);

    var s = new slice<T>(3);
    typedmemmove(tT, @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), @unsafe.Pointer.FromPinnedBox(Ꮡdst));
    fmt.Println("4 into a slice element:", s[0].B == ""u8, s[1].B, s[2].B == ""u8);

    ref var o = ref heap(new Outer(), out var Ꮡo);
    typedmemmove(tT, @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑIn), @unsafe.Pointer.FromPinnedBox(Ꮡdst));
    fmt.Println("5 into a struct field:", o.N, o.In.A, o.In.B);
}

} // end main_package
