namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial interface ΔMain {
    @string Hello();
}

partial struct hello {
    internal @string s;
}

internal static @string Hello(this hello h) { return "hello "u8 + h.s; }

partial struct embeds {
    internal int32 n;
    /*embed*/ public ΔMain Main;
}

partial struct offsets {
    internal int32 n;
    public int64 Main;
}

internal static partial void renamed() {
    ref var e = ref heap<embeds>(new embeds(1, new hello("e")), out var Ꮡe);
    var p = Ꮡe;
    fmt.Println(e.Main.Hello(), (~p).Main.Hello(), p.Main.Hello(), e);
    ref var o = ref heap<offsets>(new offsets(1, 2), out var Ꮡo);
    fmt.Println(/* unsafe.Offsetof(o.Main) */ (uintptr)8, ~@unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), /* unsafe.Offsetof(o.Main) */ (uintptr)8)), /* unsafe.Offsetof(e.Main) */ (uintptr)8);
}

} // end main_package
