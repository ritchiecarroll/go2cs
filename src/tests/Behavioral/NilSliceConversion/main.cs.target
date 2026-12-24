namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static void main() {
    var s = append(slice<@string>(default), (@string)"x", (@string)"y");
    fmt.Println(len(s), cap(s), s == nil);

    slice<byte> b = default;
    var c = appendꓸꓸꓸ(slice<byte>(default), b);
    fmt.Println(len(c), cap(c), c == nil);

    var n = slice<nint>(default);
    fmt.Println(len(n), cap(n), n == nil);

    slice<@string> zs = default;
    var t = zs[0..0];
    fmt.Println(len(t), cap(t), t == nil);

    ref var x = ref heap<nint>(7, out var Ꮡx);
    var ps = slice<@unsafe.Pointer>([@unsafe.Pointer.FromPinnedBox(Ꮡx), default]);
    var pc = appendꓸꓸꓸ(slice<@unsafe.Pointer>(default), ps);
    fmt.Println(len(pc), pc[1] == nil, ~@unsafe.Pointer.To<nint>(pc[0]));

    var (pn, pp) = (slice<@unsafe.Pointer>(default), slice<slice<@unsafe.Pointer>>(default));
    fmt.Println(len(pn), cap(pn), pn == nil, len(pp), pp == nil);
    fmt.Printf("%T %T %v\n"u8, pn, pp, slice<@unsafe.Pointer>((default)) == nil);

    pn = append(pn, (@unsafe.Pointer)(nil), @unsafe.Pointer.FromPinnedBox(Ꮡx));
    fmt.Println(len(pn), pn[0] == nil, ~@unsafe.Pointer.To<nint>(pn[1]));
}

} // end main_package
