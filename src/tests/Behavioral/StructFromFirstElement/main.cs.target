namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct only {
    internal array<byte> a = new(4);
}
partial struct two {
    internal array<int64> a = new(2);
}
partial struct more {
    internal array<int64> a = new(2);
    internal nint n;
}
partial struct nest {
    internal more m;
    internal @string s;
}
partial struct onlyNest {
    internal only o;
}
partial struct elems {
    internal array<pt> a = new(2);
}
partial struct pt {
    internal int32 x, y;
}
partial struct refs {
    internal array<@string> a = new(2);
    internal nint n;
}
partial struct onlyRefs {
    internal array<ж<nint>> a = new(2);
}
partial struct key /*[4]byte*/;
partial struct keyed {
    internal key k;
}
partial struct gen<T> {
    internal array<T> a = new(3);
}
partial struct arr2 {
    internal array<array<int16>> a = new(2, () => new(2));
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @unsafe.Pointer ptr(@unsafe.Pointer p) { return p; }

internal static void main() {
    one();
    through();
    arrays();
    inline();
}

internal partial struct one_t /*dyn*/ {
    internal int32 n;
    internal only o;
}

internal static void one() {
    @try("only", [GoFunc("one.func1")] () => {
        var t = Ꮡ(new only(array<byte>([1, 2, 3, 4])));
        var u = t.at(only.Ꮡa, 0).Reinterpret<byte, only>();
        var evalᴛ1 = u == t;
        var evalᴛ2 = t.Ꮡa.Reinterpret<array<byte>, only>() == t;
        var evalᴛ3 = ptr(@unsafe.Pointer.FromPinnedBox(t.at(only.Ꮡa, 0)));
        fmt.Println("only", evalᴛ1, u.of(only.Ꮡa).ElementRef(1), evalᴛ2, @unsafe.Pointer.To<only>(evalᴛ3) == t);
        u.of(only.Ꮡa).ElementRef(2) = 9;
        fmt.Println(t.a[2], new map<ж<only>, nint>{[t] = 5}[u]);
    });
    @try("two", [GoFunc("one.func2")] () => {
        var t = Ꮡ(new two(array<int64>([1, 2])));
        var u = t.at(two.Ꮡa, 0).Reinterpret<int64, two>();
        fmt.Println("two", u == t, u.of(two.Ꮡa).ElementRef(1), t.Ꮡa.Reinterpret<array<int64>, two>() == t);
        u.of(two.Ꮡa).ElementRef(1) = 9;
        (t.at(two.Ꮡa, 0).Reinterpret<int64, two>()).Value.AssignFrom(new two(array<int64>([7, 8])));
        fmt.Println(t.a);
    });
    @try("more", [GoFunc("one.func3")] () => {
        var t = Ꮡ(new more(array<int64>([1, 2]), 3));
        var u = t.at(more.Ꮡa, 0).Reinterpret<int64, more>();
        fmt.Println("more", u == t, u.n, t.Ꮡa.Reinterpret<array<int64>, more>() == t);
        u.n = 8;
        fmt.Println(t.n);
    });
    @try("nest", [GoFunc("one.func4")] () => {
        var t = Ꮡ(new nest(new more(array<int64>([1, 2]), 3), "s"));
        var u = t.Ꮡm.at(more.Ꮡa, 0).Reinterpret<int64, nest>();
        fmt.Println("nest", u == t, u.s, t.Ꮡm.at(more.Ꮡa, 0).Reinterpret<int64, more>() == t.Ꮡm, t.Ꮡm.Ꮡa.Reinterpret<array<int64>, nest>() == t);
        u.s = "z";
        fmt.Println(t.s);
    });
    @try("onlyNest", [GoFunc("one.func5")] () => {
        var t = Ꮡ(new onlyNest(new only(array<byte>([1, 2, 3, 4]))));
        fmt.Println("onlyNest", t.Ꮡo.at(only.Ꮡa, 0).Reinterpret<byte, onlyNest>() == t, t.Ꮡo.at(only.Ꮡa, 0).Reinterpret<byte, only>() == t.Ꮡo, t.Ꮡo.Ꮡa.Reinterpret<array<byte>, onlyNest>() == t);
    });
    @try("elems", [GoFunc("one.func6")] () => {
        var t = Ꮡ(new elems(array<pt>([new(1, 2), new(3, 4)])));
        fmt.Println("elems", t.at(elems.Ꮡa, 0).Reinterpret<pt, elems>() == t, t.at(elems.Ꮡa, 0).Ꮡx.Reinterpret<int32, elems>() == t, t.at(elems.Ꮡa, 0).Ꮡx.Reinterpret<int32, pt>() == t.at(elems.Ꮡa, 0));
        var u = t.at(elems.Ꮡa, 0).Ꮡx.Reinterpret<int32, elems>();
        u.of(elems.Ꮡa).ElementRef(1).y = 40;
        fmt.Println(t.a);
    });
    @try("refs", [GoFunc("one.func7")] () => {
        var t = Ꮡ(new refs(array<@string>(["a", "b"]), 2));
        var u = t.at(refs.Ꮡa, 0).Reinterpret<@string, refs>();
        fmt.Println("refs", u == t, u.of(refs.Ꮡa).ElementRef(1), u.n);
        var v = Ꮡ(new onlyRefs());
        var w = v.at(onlyRefs.Ꮡa, 0).Reinterpret<ж<nint>, onlyRefs>();
        w.of(onlyRefs.Ꮡa).ElementRef(1) = @new<nint>();
        fmt.Println(w == v, v.a[1] != nil);
    });
    @try("keyed", [GoFunc("one.func8")] () => {
        var t = Ꮡ(new keyed(new key(new byte[]{1, 2}.array(4))));
        fmt.Println("keyed", t.of(keyed.Ꮡk).at<byte>(0).Reinterpret<byte, keyed>() == t, t.Ꮡk.Reinterpret<key, keyed>() == t, @unsafe.Pointer.To<key>(@unsafe.Pointer.FromPinnedBox(t)) == t.Ꮡk);
    });
    @try("gen", [GoFunc("one.func9")] () => {
        var t = Ꮡ(new gen<uint32>(array<uint32>([1, 2, 3])));
        var u = t.at(gen<uint32>.Ꮡa, 0).Reinterpret<uint32, gen<uint32>>();
        u.of(gen<uint32>.Ꮡa).ElementRef(2) = 30;
        fmt.Println("gen", u == t, t.a);
        var v = Ꮡ(new arr2());
        var x = v.at(arr2.Ꮡa, 0).at<int16>(0).Reinterpret<int16, arr2>();
        x.of(arr2.Ꮡa).ElementRef(1)[1] = 5;
        fmt.Println(x == v, v.at(arr2.Ꮡa, 0).Reinterpret<array<int16>, arr2>() == v, v.a);
    });
    @try("slice", [GoFunc("one.func10")] () => {
        var s = new slice<only>(3, () => new());
        fmt.Println("slice", Ꮡ(s, 1).at(only.Ꮡa, 0).Reinterpret<byte, only>() == Ꮡ(s, 1), Ꮡ(s, 1).at(only.Ꮡa, 0).Reinterpret<byte, only>() == Ꮡ(s, 0), Ꮡ(s, 1).Ꮡa.Reinterpret<array<byte>, only>() == Ꮡ(s, 1));
        var m = new slice<more>(2, () => new());
        fmt.Println(Ꮡ(m, 1).at(more.Ꮡa, 0).Reinterpret<int64, more>() == Ꮡ(m, 1));
        var b = new slice<byte>(8);
        var o = Ꮡ(b, 4).Reinterpret<byte, only>();
        o.of(only.Ꮡa).ElementRef(1) = 3;
        fmt.Println(b, o == Ꮡ(b, 4).Reinterpret<byte, only>(), o.Reinterpret<only, byte>() == Ꮡ(b, 4));
    });
    @try("fields", [GoFunc("one.func11")] () => {
        var t = Ꮡ(new one_t());
        var u = t.of(one_t.Ꮡo).at(only.Ꮡa, 0).Reinterpret<byte, only>();
        u.of(only.Ꮡa).ElementRef(3) = 6;
        fmt.Println("fields", u == t.of(one_t.Ꮡo), (~t).o.a);
        ref var g = ref heap(new only(), out var Ꮡg);
        var v = Ꮡg.at(only.Ꮡa, 0).Reinterpret<byte, only>();
        v.of(only.Ꮡa).ElementRef(0) = 2;
        fmt.Println(v == Ꮡg, g.a, @unsafe.Pointer.FromPinnedBox(v) == @unsafe.Pointer.FromPinnedBox(Ꮡg));
    });
}

} // end main_package
