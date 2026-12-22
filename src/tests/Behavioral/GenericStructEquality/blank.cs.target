namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct blanks {
    internal nint a;
    internal nint _;
    internal nint b;
    internal @string __;
}

partial struct onlyBlank {
    internal nint _;
}

partial struct blankBox<T> {
    internal T v;
    internal T _;
}

partial struct nested {
    /*embed*/ internal blanks blanks;
    internal blanks @in;
    internal array<blanks> arr = new(2);
}

partial struct noCompare {
    internal nint n;
    internal slice<nint> _;
}

partial struct sized {
    internal nint n;
    internal array<nint> a = new(2);
}
partial struct padded {
    internal nint a;
    internal sized _;
    internal array<nint> __ = new(3);
    internal nint b;
    internal sized ___;
}
partial struct paddedBox<T> {
    internal T v;
    internal sized _;
}

partial struct underscored {
    internal nint a;
    internal nint _;
    [GoName("__")] internal nint __;
    internal nint ___;
}

partial struct underscoredEmbed {
    /*embed*/ internal underscored underscored;
}

partial struct bits {
    internal int32 a;
    internal int32 _;
    internal int32 b;
}

internal static nint noted(nint n) {
    fmt.Println("evaluated", n);
    return n;
}

internal partial struct blankFields_anon1 /*dyn*/ {
    internal nint a;
    internal nint _;
}

internal static void blankFields() { GoFrame ᒐ = default; try {
    var x = new blanks(1, 7, 2, "x");
    var y = new blanks(1, noted(8), 2, "y");
    var z = new blanks(1, 7, 3, "x");
    fmt.Println(x == y, x != y, x == z, x);
    fmt.Printf("%v %+v\n"u8, y, y);

    any ax = x, ay = y;
    fmt.Println(AreEqual(ax, ay), !AreEqual(ax, ay));

    var keys = new map<blanks, nint>{};
    keys[x]++;
    keys[y]++;
    keys[z]++;
    fmt.Println(len(keys), keys[new blanks(a: 1, b: 2)]);

    var anys = new map<any, nint>{};
    anys[x]++;
    anys[y]++;
    fmt.Println(len(anys));

    fmt.Println(new onlyBlank(1) == new onlyBlank(2), len(new map<onlyBlank, bool>{[new(1)] = true, [new(2)] = true}));
    fmt.Println(new blankBox<@string>("v", "a") == new blankBox<@string>("v", "b"), new blankBox<@string>("v", "a") == new blankBox<@string>("w", "a"));

    var n1 = new nested(x, x, array<blanks>([x, y]));
    var n2 = new nested(y, y, array<blanks>([y, x]));
    fmt.Println(n1 == n2, len(new map<nested, bool>{[n1.ΔClone()] = true, [n2.ΔClone()] = true}));

    var anon1 = new blankFields_anon1(1, 2);
    var anon2 = new blankFields_anon1(1, 3);
    fmt.Println(anon1 == anon2, anon1);

    var p1 = new padded();
    var p2 = new padded(a: 1, b: 2);
    var p3 = new padded(1, new sized(5, array<nint>([6, 7])), array<nint>([8, 9, 10]), 2, new sized(n: 4));
    fmt.Println(p1, @new<padded>().Value);
    fmt.Println(p2, p3, p2 == p3);
    fmt.Println(new paddedBox<nint>(), new paddedBox<nint>(v: 1), new paddedBox<nint>(1, new sized(n: 3)));

    ref var w1 = ref heap<underscored>(out var Ꮡw1);
    w1 = new underscored(1, 2, 3, 4);
    var w2 = new underscored(1, 5, 9, 4);
    var w3 = new underscored(a: 1, __: 3);
    fmt.Println(w1 == w2, w1 == w3, len(new map<underscored, nint>{[w1] = 1, [w2] = 2, [w3] = 3}));
    fmt.Println(w1, w2, w3);
    var q = Ꮡw1.Ꮡ__;
    q.Value = 7;
    ref var e = ref heap<underscoredEmbed>(new underscoredEmbed(w1), out var Ꮡe);
    var r = Ꮡe.of(underscoredEmbed.Ꮡ__);
    r.Value++;
    fmt.Println(w1.__, e.__, e == new underscoredEmbed(w1));

    ref var b1 = ref heap<bits>(out var Ꮡb1);
    b1 = new bits(a: 1, b: 2);
    var b2 = new bits(a: 1, b: 2);
    (@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡb1), 4))).Value = 9;
    fmt.Println(@unsafe.Pointer.LoadArray<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡb1), 3), b1 == b2, AreEqual(((any)b1), ((any)b2)), len(new map<bits, bool>{[b1] = true, [b2] = true}));

    defer([GoFunc("blankFields.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    any u = new noCompare(1, default), v = new noCompare(1, default);
    fmt.Println(AreEqual(u, v));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
