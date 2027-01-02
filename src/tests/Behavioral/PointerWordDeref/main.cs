namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct rec {
    internal nint n;
    internal @string s;
    internal bool b;
    internal any a;
    internal map<@string, nint> m;
    internal ж<nint> q;
    internal slice<nint> l;
    internal int32 i;
}

internal static void setBool(@unsafe.Pointer p) { (@unsafe.Pointer.To<bool>(p)).Value = true; }
internal static void setString(@unsafe.Pointer p, @string s) { (@unsafe.Pointer.To<@string>(p)).Value = s; }
internal static void setAny(@unsafe.Pointer p, any a) { (@unsafe.Pointer.To<any>(p)).ValueSlot = a; }
internal static void setInt32(@unsafe.Pointer p, int32 i) { (@unsafe.Pointer.To<int32>(p)).Value = i; }
internal static nint getInt(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<nint>(p); }
internal static @unsafe.Pointer getWord(@unsafe.Pointer p) {
    return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p));
}
internal static ж<@string> typed(@unsafe.Pointer p) { return @unsafe.Pointer.To<@string>(p); }

internal static void setWord(@unsafe.Pointer p, @unsafe.Pointer w) { @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), w); }

internal static ж<nint> number(uintptr u) { return @unsafe.Pointer.To<nint>((@unsafe.Pointer)u); }

internal static partial void main() {
    ref var r = ref heap(new rec(), out var Ꮡr);
    r.n = 9;
    ref var x = ref heap<nint>(5, out var Ꮡx);
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    r.q = Ꮡx;
    r.m = m;
    @unsafe.Pointer @base = @unsafe.Pointer.FromPinnedBox(Ꮡr);
    [GoFunc("main.func1")] @unsafe.Pointer at(uintptr off) => @unsafe.Add(@base, off);
    setBool(at(/* unsafe.Offsetof(r.b) */ (uintptr)24));
    setString(at(/* unsafe.Offsetof(r.s) */ (uintptr)8), "text");
    setAny(at(/* unsafe.Offsetof(r.a) */ (uintptr)32), slice<any>([(nint)1, (@string)"x"]));
    setInt32(at(/* unsafe.Offsetof(r.i) */ (uintptr)88), -7);
    fmt.Println(r.n, r.s, r.b, r.a, r.i);
    fmt.Println(getInt(@base), getInt(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡn)));
    fmt.Println(getWord(@unsafe.Pointer.FromBox(Ꮡr.Ꮡq)) == @unsafe.Pointer.FromPinnedBox(Ꮡx), getWord(at(/* unsafe.Offsetof(r.m) */ (uintptr)48)) == ~Ꮡ(@unsafe.Pointer.OfWordValue(m)));
    typed(at(/* unsafe.Offsetof(r.s) */ (uintptr)8)).Value += " more"u8;
    fmt.Println(r.s);
    ref var y = ref heap<nint>(6, out var Ꮡy);
    setWord(@unsafe.Pointer.FromBox(Ꮡr.Ꮡq), @unsafe.Pointer.FromPinnedBox(Ꮡy));
    fmt.Println(r.q.Value);
    setWord(@unsafe.Pointer.FromBox(Ꮡr.Ꮡq), nil);
    fmt.Println(r.q == nil);
    fmt.Println(number((uintptr)Ꮡx).Value);
    keptNumbers();
    throughFunctions();
}

} // end main_package
