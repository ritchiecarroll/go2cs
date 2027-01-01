namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct shelf {
    internal array<nint> a = new(3);
    internal slice<nint> s;
    internal nint f;
    internal ж<shelf> next;
    internal error err;
    internal any any;
    internal Func<nint, nint> get;
}

internal static nint say(@string s, nint n) {
    fmt.Print(s, " ");
    return n;
}

internal static nint show(slice<nint> s) {
    fmt.Print(s, " ");
    return len(s);
}

internal static (nint, nint) both(@string s) {
    fmt.Print(s, " ");
    return (7, 8);
}

internal static channel<nint> filled(nint n) {
    var c = new channel<nint>(1);
    c.ᐸꟷ(n);
    return c;
}

internal static error noError() { return default; }
internal static void keyed<K>(map<K, nint> m, K _) { fmt.Print(len(m), " "); }

internal static ж<shelf> at(this ж<shelf> Ꮡt, @string s) {
    fmt.Print(s, " ");
    return Ꮡt;
}

internal static nint plus(this shelf t, nint n) {
    t = t.ΔClone();

    return t.f + n;
}

internal static nint add(this ref shelf t, nint n) {
    t.f += n;
    return t.f;
}

partial struct code {
    internal nint n;
}

internal static @string Error(this code e) { return fmt.Sprint("code", e.n); }

partial struct fault {
    internal nint n;
}

internal static @string Error(this ref fault p) { return fmt.Sprint("fault", p.n); }

partial struct label /*@string*/;

internal static UntypedInt wide => /* 1 << 40 */ 1099511627776;

internal static nint shared;

internal static void blankElement() {
    array<nint> a = new(3);
    var s = new slice<nint>(3);
    var m = new map<nint, nint>{};
    var t = Ꮡ(new shelf(s: new slice<nint>(3)));
    (_, a[say("left", 1)]) = (say("right", 5), 1);
    fmt.Println(a);
    (a[say("left", 2)], _) = (say("right", 5), 1);
    fmt.Println(a);
    (_, a[say("left", 2)]) = (5, say("right", 6));
    fmt.Println(a);
    (_, s[say("left", 1)]) = (say("right", 5), 1);
    fmt.Println(s);
    (_, m[say("left", 1)]) = (say("right", 5), 1);
    fmt.Println(m);
    (_, t.at("left").f) = (say("right", 5), 1);
    fmt.Println(t.f);
    var evalᴛ1 = t.at("left");
    var evalᴛ2 = say("right", 5);
    (_, (evalᴛ1.Ꮡf).Value) = (evalᴛ2, 2);
    fmt.Println(t.f);
    (_, t.at("left").a[say("index", 1)]) = (say("right", 5), 2);
    fmt.Println(t.a);
    (_, _, a[say("left", 1)]) = (say("right", 5), say("mid", 6), 3);
    fmt.Println(a);
    (_, a[say("left", 1)], _) = (say("right", 5), 9, say("last", 6));
    fmt.Println(a);
    (_, a[say("left", 0)]) = both("right");
    fmt.Println(a);
    (_, a[say("left", 1)]) = (a[say("right", 0)], a[0]);
    fmt.Println(a);
    var c = filled(4);
    (_, a[say("left", 1)]) = (say("right", 1), ᐸꟷ(c));
    fmt.Println(a);
    (_, a[say("left", 1)]) = (ᐸꟷ(filled(3)), ᐸꟷ(filled(5)));
    fmt.Println(a);
}

internal partial struct blankValue__ /*dyn*/ {
    internal nint q;
}

internal static void blankValue() {
    ref var a = ref heap(new array<nint>(3), out var Ꮡa);
    var t = Ꮡ(new shelf(f: 1));
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    nint y = 2;
    (_, x) = ((Func<nint>)([GoFunc("blankValue.func1")] nint () => 4), 5);
    (_, a[say("left", 0)]) = ((Func<nint, nint>)([GoFunc("blankValue.func2")] (nint n) => n), say("right", 2));
    (_, a[say("left", 1)]) = ((Func<@string, nint, nint>)(say), say("right", 3));
    var evalᴛ1 = say("left", 2);
    var evalᴛ2 = say("right", 4);
    var tʗ1 = t;
    
    var recvʗ1 = (~t).ΔClone();
    (_, a[evalᴛ1]) = ((Func<nint, nint>)([GoWrapper("shelf.plus-fm")] (nint p1) => recvʗ1.plus(p1)), evalᴛ2);
    fmt.Println(x, a);
    var evalᴛ3 = say("left", 0);
    var tʗ2 = t;
        (_, a[evalᴛ3]) = ((Func<nint, nint>)([GoWrapper("(*shelf).add-fm")] (nint p1) => tʗ2.add(p1)), say("right", 5));
        (_, a[say("left", 1)]) = ((Func<@string, @string>)(strings.ToUpper), say("right", 6));
    (_, a[say("left", 2)]) = ((Action<map<nint, nint>, nint>)(keyed<nint>), say("right", 7));
    fmt.Println(a);
    (_, a[say("left", 0)]) = ("text", say("right", 8));
    (_, a[say("left", 1)]) = (1.5D, say("right", 9));
    (_, a[say("left", 2)]) = ((rune)'x', say("right", 10));
    fmt.Println(a);
    (_, a[say("left", 0)]) = (wide, say("right", 11));
    (_, a[say("left", 1)]) = (1D.i(), say("right", 12));
    (_, a[say("left", 2)]) = (noError(), say("right", 13));
    fmt.Println(a);
    (_, a[say("left", 0)]) = (slice<nint>(default), say("right", 14));
    (_, a[say("left", 1)]) = ((ж<shelf>)nil, say("right", 15));
    (_, a[say("left", 2)]) = (new blankValue__(4), say("right", 16));
    fmt.Println(a);
    (_, a[say("left", 0)]) = (array<nint>([1, 2]), say("right", 17));
    (_, a[say("left", 1)]) = (new map<@string, nint>{["k"] = 1}, say("right", 18));
    (_, a[say("left", 2)]) = (@unsafe.Pointer.FromPinnedBox(t), say("right", 19));
    fmt.Println(a);
    var evalᴛ4 = say("left", 0);
    var evalᴛ5 = say("right", 20);
    (_, a[evalᴛ4]) = (a, evalᴛ5);
    (_, a[say("left", 1)]) = (Ꮡa, say("right", 21));
    (_, a[say("left", 2)]) = (Ꮡx, say("right", 22));
    fmt.Println(a);
    var evalᴛ6 = say("left", 0);
    var evalᴛ7 = say("right", 23);
    (_, a[evalᴛ6]) = (x < y, evalᴛ7);
    var evalᴛ8 = say("left", 1);
    var evalᴛ9 = say("right", 24);
    (_, a[evalᴛ8]) = ((t).GoValue(), evalᴛ9);
    (_, a[say("left", 2)]) = ((Action)(default), say("right", 25));
    fmt.Println(a);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object anyˢ = (@string)"any"u8;
private static readonly @string nameˢ = "name"u8;

internal static partial void blankBesideTypes() {
    var t = Ꮡ(new shelf(f: 1));
    (_, t.err) = (say("one", 1), new code(2));
    fmt.Println(t.err);
    (_, t.err) = (say("one", 1), new faultжerror(Ꮡ(new fault(3))));
    fmt.Println(t.err);
    (_, t.any) = (say("one", 1), anyˢ);
    fmt.Println(t.any);
    (_, t.any) = (say("one", 1), (nint)7);
    fmt.Println(t.any);
    (_, t.any, t.next) = (say("one", 1), default, default);
    fmt.Println(t.any, t.next.OrTypedNil());
    var evalᴛ1 = say("one", 1);
    var tʗ1 = t;
    
    var recvʗ1 = (~t).ΔClone();
    (_, t.get) = (evalᴛ1, [GoWrapper("shelf.plus-fm")] (nint p1) => recvʗ1.plus(p1));
    fmt.Println(t.get(1));
    (_, t.get) = (say("one", 1), [GoFunc("blankBesideTypes.func1")] (nint n) => n * 2);
    fmt.Println(t.get(4));
    label l = default;
    (_, l) = (say("one", 1), nameˢ);
    @string str = "";
    _ = 0;
    (str, _) = ("str", say("two", 2));
    fmt.Println(l, str);
    uint8 narrow = default;
    (_, narrow) = (say("one", 1), 200);
    (_, narrow) = (1, (uint8)(narrow + 100));
    float32 half = default;
    (_, half) = (1, 0.1F);
    fmt.Println(narrow, half);
    Δio.Reader r = default;
    (_, r) = (say("one", 1), new strings_ReaderжReader(strings.NewReader("r")));
    fmt.Println(r != nil);
    array<array<nint>> rows = new(2, () => new(2));
    var row = array<nint>([1, 2]);
    ref var rowsᴛ1 = ref rows[say("left", 1)];
    (_, var rowsᴛ2) = (say("right", 1), row.Clone());
    rowsᴛ1.Assign(rowsᴛ2);
    row[0] = 9;
    fmt.Println(rows);
    (_, shared) = (say("one", 1), 3);
    fmt.Println(shared);
    var m = new map<@string, slice<nint>>{};
    (_, m["k"]) = (say("one", 1), slice<nint>([1]));
    var evalᴛ2 = say("left", 0);
    var evalᴛ3 = say("right", 1);
    (_, m["k"][evalᴛ2]) = (evalᴛ3, 2);
    var mm = new map<@string, map<@string, nint>>{["a"] = new map<@string, nint>{}};
    var evalᴛ4 = say("one", 1);
    (_, builtin.MapRef(mm["a"])["b"]) = (evalᴛ4, 2);
    fmt.Println(m, mm);
}

internal static void blankStores() { GoFrame ᒐ = default; try {
    nint i = 0;
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    nint y = 2;
    var s = new slice<nint>(3);
    (_, i, s[i]) = (1, 2, 3);
    fmt.Println(i, s);
    var q = s;
    (_, s[0], x) = (1, 8, q[0]);
    fmt.Println(s, x);
    var p = Ꮡx;
    (_, p.Value, y) = (1, 6, x);
    fmt.Println(x, y);
    (x, _, y) = (y, 1, x);
    fmt.Println(x, y);
    var t = Ꮡ(new shelf(f: 1));
    var old = t;
    (_, t, t.f) = (1, Ꮡ(new shelf(f: 2)), 12);
    fmt.Println(t.f, old.f);
    (s[0], _) = (4, show(s));
    fmt.Println(s);
    (_, s[1]) = (show(s), 5);
    fmt.Println(s);
    var sʗ1 = s;
    defer([GoFunc("blankStores.func1")] () => {
        fmt.Println(recover() != nil, sʗ1);
    }, ref ᒐ);
    ж<shelf> none = default;
    (s[2], _) = (4, none.f);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial (V z, error err) blankGeneric<K, V>(map<K, V> m, K k, V v, Func<V> f) {
    V z = builtin.GoZero<V>();
    error err = default;
    k = k.ΔCopy();
    v = v.ΔCopy();

    (_, m[k]) = (f(), v.ΔCopy());
    (_, z) = (v, m[k, builtin.GoZero<V>].ΔCopy());
    var evalᴛ1 = f();
    (z, _) = (m[k, builtin.GoZero<V>].ΔCopy(), evalᴛ1);
    (_, err) = (f(), new code(4));
    _ = f();
    _ = errors.New("dropped");
    return (z, err);
}

internal static void blankClauses() {
    nint i = 0;
    nint x = 0;
    for ((i, _) = (0, say("init", 1)); i < 2; (_, i) = (say("post", 1), i + 1)) {
        fmt.Print(i, " ");
    }
    (_, x) = (say("if", 1), 2); if (x == 2) {
        fmt.Println(x);
    }
    (_, x) = (say("switch", 1), 3);
    switch (x) {
    case 3: {
        fmt.Println(x);
        break;
    }}

    func([GoFunc("blankClauses.func1")] (nint _Δp0) => {
        (_, x) = (say("literal", 1), 4);
    })(0);
    fmt.Println(x);
    _ = say("both", 1);
    _ = say("blank", 2);
    fmt.Println();
}

internal static void blanks() {
    blankElement();
    blankValue();
    blankBesideTypes();
    blankStores();
    var m = new map<@string, nint>{};
    var (ᴛ1, ᴛ2) = blankGeneric(m, (@string)"k", 3, [GoFunc("blanks.func1")] nint () => say("f", 4));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(m);
    blankClauses();
}

} // end main_package
