namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct rec {
    internal nint a;
    internal @string s;
}

partial struct holder {
    internal @string name;
    internal @unsafe.Pointer p;
}

internal static void setInt(@unsafe.Pointer p, nint v) { (@unsafe.Pointer.To<nint>(p)).Value = v; }
internal static void setString(@unsafe.Pointer p, @string v) { (@unsafe.Pointer.To<@string>(p)).Value = v; }
internal static void setBool(@unsafe.Pointer p, bool v) { (@unsafe.Pointer.To<bool>(p)).Value = v; }
internal static void setAny(@unsafe.Pointer p, any v) { (@unsafe.Pointer.To<any>(p)).ValueSlot = v; }
internal static void setWord(@unsafe.Pointer p, @unsafe.Pointer v) { @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), v); }
internal static void clearWord(@unsafe.Pointer p) { @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), default); }
internal static nint getInt(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<nint>(p); }
internal static @string getString(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<@string>(p); }
internal static ж<rec> getRec(@unsafe.Pointer p) { return @unsafe.Pointer.To<rec>(p); }

internal static void main() {
    ref var i = ref heap(new nint(), out var Ꮡi);
    ref var s = ref heap(new @string(), out var Ꮡs);
    ref var b = ref heap(new bool(), out var Ꮡb);
    ref var a = ref heap<any>(out var Ꮡa);
    ref var q = ref heap<ж<rec>>(out var Ꮡq);
    ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
    ref var r = ref heap(new rec(), out var Ꮡr);

    r = new rec(7, "seven");
    ref var m2 = ref heap<map<@string, nint>>(out var Ꮡm2);

    m2 = new map<@string, nint>{["k"] = 3};

    setInt(@unsafe.Pointer.FromPinnedBox(Ꮡi), 5);
    setString(@unsafe.Pointer.FromPinnedBox(Ꮡs), "five");
    setBool(@unsafe.Pointer.FromPinnedBox(Ꮡb), true);
    setAny(@unsafe.Pointer.FromPinnedBox(Ꮡa), 5.5D);
    fmt.Println(i, s, b, a);

    setWord(@unsafe.Pointer.FromBox(Ꮡq), @unsafe.Pointer.FromPinnedBox(Ꮡr));
    setWord(@unsafe.Pointer.FromPinnedBox(Ꮡm), ~Ꮡ(@unsafe.Pointer.OfWordValue(m2)));
    fmt.Println(q.s, q == Ꮡr, m["k"]);
    clearWord(@unsafe.Pointer.FromBox(Ꮡq));
    clearWord(@unsafe.Pointer.FromPinnedBox(Ꮡm));
    setAny(@unsafe.Pointer.FromPinnedBox(Ꮡa), default);
    fmt.Println(q == nil, m == nil, a == nil);

    fmt.Println(getInt(@unsafe.Pointer.FromPinnedBox(Ꮡi)), getString(@unsafe.Pointer.FromPinnedBox(Ꮡs)), getRec(@unsafe.Pointer.FromPinnedBox(Ꮡr)).a);

    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡr);
    ((@unsafe.Pointer.To<rec>(p))).a++;
    ((@unsafe.Pointer.To<rec>(p))).s += "!"u8;
    fmt.Println(r);

    var h = Ꮡ(new holder("h", @unsafe.Pointer.FromPinnedBox(Ꮡr)));
    fmt.Println(((@unsafe.Pointer.To<rec>(h.p))).s);

    h.p = @unsafe.Pointer.FromPinnedBox(Ꮡ(new rec(1, "one")));
    fmt.Println((@unsafe.Pointer.To<rec>(h.p)).s);
    nint n = 0;
    (n, h.p) = (2, @unsafe.Pointer.FromPinnedBox(Ꮡ(new rec(2, "two"))));
    fmt.Println(n, (@unsafe.Pointer.To<rec>(h.p)).s);
    h.p = default;
    fmt.Println(h.p == nil);
    h.p = @unsafe.Pointer.FromPinnedBox(Ꮡi);
    fmt.Println(~@unsafe.Pointer.To<nint>(h.p));
}

} // end main_package
