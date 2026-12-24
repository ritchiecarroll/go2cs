namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct raw /*[]byte*/;

partial struct Δrecord {
    internal @string name;
    internal slice<byte> b;
    internal raw r;
}

partial struct encoder {
    internal @unsafe.Pointer at;
}

internal static @string text⁔(/*this*/ encoder e) { return ~@unsafe.Pointer.To<@string>(e.at); }

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    var x = (uintptr)p;
    return (@unsafe.Pointer)((uintptr)(x ^ 0));
}

internal static @string text(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<@string>(p); }

internal static @string quote(@unsafe.Pointer p) {
    @string s = ~@unsafe.Pointer.To<@string>(p);
    var @out = slice<byte>([(byte)'"']);

    foreach (var i in range(len(s))) {
        @out = append(@out, s[i]);
    }

    return (@string)append(@out, (byte)'"');
}

internal static void main() {
    ref var b = ref heap<slice<byte>>(slice<byte>("hello"u8), out var Ꮡb);
    ref var r = ref heap<raw>((raw)slice<byte>((@string)"defined"u8), out var Ꮡr);
    var x = Ꮡ(new Δrecord("n", slice<byte>("field"u8), (raw)slice<byte>((@string)"defined field"u8)));

    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡb);
    var evalᴛ1 = text(p);
    var evalᴛ2 = quote(p);
    var evalᴛ3 = new encoder(p).text();
    fmt.Println(~Ꮡb.Reinterpret<slice<byte>, @string>(), ~@unsafe.Pointer.To<@string>(p), evalᴛ1, evalᴛ2, evalᴛ3);
    fmt.Println(text(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡb))));
    System.GC.KeepAlive(Ꮡb);
    fmt.Println(text(@unsafe.Pointer.FromPinnedBox(Ꮡr)), text(@unsafe.Pointer.FromPinnedBox(x.Ꮡb)), text(@unsafe.Pointer.FromPinnedBox(x.Ꮡr)));

    ref var w = ref heap<slice<byte>>(b[1..3], out var Ꮡw);
    fmt.Println(text(@unsafe.Pointer.FromPinnedBox(Ꮡw)), len(text(@unsafe.Pointer.FromPinnedBox(Ꮡw))));

    var all = slice<slice<byte>>([b, w, slice<byte>("last"u8)]);
    fmt.Println(text(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 0))), text(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 2))));

    @string s = text(p);
    b[0] = (byte)'J';
    fmt.Println(s, text(p));

    b = append(b, ((@string)" there").ꓸꓸꓸ);
    fmt.Println(text(p), len(text(p)));

    ref var none = ref heap<slice<byte>>(out var Ꮡnone);
    fmt.Println(text(@unsafe.Pointer.FromPinnedBox(Ꮡnone)) == ""u8, quote(@unsafe.Pointer.FromPinnedBox(Ꮡnone)));
}

} // end main_package
