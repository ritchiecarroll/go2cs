namespace go;

using fmt = fmt_package;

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

    defer([GoFunc("blankFields.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    any u = new noCompare(1, default), v = new noCompare(1, default);
    fmt.Println(AreEqual(u, v));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
