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

    ref var n = ref heap<slice<nint>>(slice<nint>(default), out var Ꮡn);
    fmt.Println(len(n), cap(n), n == nil);

    slice<@string> zs = default;
    var t = zs[0..0];
    fmt.Println(len(t), cap(t), t == nil);

    var ps = append(slice<@unsafe.Pointer>(default), @unsafe.Pointer.FromPinnedBox(Ꮡn), (@unsafe.Pointer)(nil));
    fmt.Println(len(ps), ps[1] == nil, slice<@unsafe.Pointer>(default) == nil, slice<slice<@unsafe.Pointer>>(default) == nil);

    var ms = append(slice<map<@string, @unsafe.Pointer>>(default), (map<@string, @unsafe.Pointer>)(default));
    fmt.Println(len(ms), ms[0] == nil, (@unsafe.Pointer)default == nil, ((ж<@unsafe.Pointer>)nil) == nil);
}

} // end main_package
