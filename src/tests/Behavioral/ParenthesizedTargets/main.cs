namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal nint val;
    internal ж<node> next;
    internal array<nint> arr = new(3);
    internal map<@string, nint> tags;
}

internal static void swap(ref nint a, ref nint b) { (a, b) = ((b), (a)); }

internal static void swapPlain(ref nint a, ref nint b) { (a, b) = (b, a); }

internal static void swapAny<T>(ref T a, ref T b) { builtin.swap(ref a, ref b); }

internal static (nint, nint) pair() { return (7, 8); }

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panicked:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void variables() {
    ref var p = ref heap<ж<nint>>(out var Ꮡp);
    p = @new<nint>();
    nint y = 2;
    p.Value = 1;
    (p.Value, y) = (y, (p.Value));
    fmt.Println("deref", p.Value, y);

    var q = @new<nint>();
    nint z = 2;
    q.Value = 1;
    (q.Value, z) = (z, q.Value);
    fmt.Println("plain", q.Value, z);

    (p.Value, y) = (y, p.Value);
    fmt.Println("deref target", p.Value, y);
    (y, p.Value) = ((p.Value), y);
    fmt.Println("deref second", p.Value, y);
    ((Ꮡp.ValueSlot).Value, q.Value) = ((q.Value), ((Ꮡp.ValueSlot).Value));
    var pp = Ꮡp;
    ((pp.ValueSlot).Value, q.Value) = ((q.Value), ((pp.ValueSlot).Value));
    (q.Value, z) = (z + 10, ((pp.ValueSlot).Value));
    fmt.Println("two levels", p.Value, q.Value, z);

    nint a = 1;
    nint b = 2;
    nint c = 3;
    (a, b) = ((b), (a));
    fmt.Println("names", a, b);
    (a, b, c) = (c, (a), b);
    fmt.Println("three", a, b, c);
    (a, _) = (b, c);
    (_, b) = pair();
    fmt.Println("blank", a, b);
    var (ᴛ1, ᴛ2) = pair();
    (a, p.Value) = (ᴛ1, ᴛ2);
    fmt.Println("results", a, p.Value);
    (a, b) = (1, 1);
    foreach (var _ᴛ1 in range(5)) {
        (a, b) = (b, (a) + b);
    }
    fmt.Println("fibonacci", a, b);
}

internal static void elements() {
    var s = slice<nint>([1, 2, 3, 4]);
    nint i = 0;
    (s[0], s[1]) = (s[1], s[0]);
    fmt.Println("slice", s);
    (i, s[i]) = (2, 9);
    fmt.Println("index first", i, s);
    (s[i], s[3]) = (s[3], s[i]);
    fmt.Println("operand", s);
    var p = Ꮡ(s, 1);
    (p.Value, s[i]) = (s[i], (p.Value) + 20);
    fmt.Println("alias", s);

    ref var arr = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡarr);
    var pa = Ꮡarr;
    (arr[0], arr[2]) = (arr[2], arr[0]);
    ((pa.Value)[1], pa.Value[2]) = (pa.Value[2], (pa.Value)[1]);
    fmt.Println("array", arr);

    var m = new map<@string, nint>{["a"] = 1, ["b"] = 2};
    (m["a"], m["b"]) = (m["b"], m["a"]);
    (m["c"], i) = (i, (m["a"]));
    (m["d"], m["e"]) = (4, 5);
    fmt.Println("map", m, i);

    var grid = slice<slice<nint>>([[1, 2], [3, 4]]);
    (grid[0][1], grid[1][0]) = (grid[1][0], grid[0][1]);
    (grid[0], grid[1]) = (grid[1], grid[0]);
    fmt.Println("nested", grid);
}

internal partial struct fields_r /*dyn*/ {
    internal nint f, g;
}

internal static void fields() {
    ref var n = ref heap<node>(new node(val: 1, tags: new map<@string, nint>{}), out var Ꮡn);
    n.next = Ꮡ(new node(val: 2));
    (n.val, n.next.val) = (n.next.val, n.val);
    nint y = 6;
    (n.val, y) = (y, (n.val));
    ((n.next.Value).val, y) = (y, (n.next.Value).val);
    fmt.Println("field", n.val, n.next.val, y);
    fields_r r = default;
    (r.f, r.g) = (1, 2);
    (r.f, r.g) = ((r.g), (r.f));
    fmt.Println("two fields", r);
    (n.arr[0], n.arr[1]) = (5, n.val);
    (n.arr[1], n.arr[0]) = (n.arr[0], n.arr[1]);
    (n.tags["x"], n.tags["y"]) = (n.arr[0], n.arr[1]);
    fmt.Println("field parts", n.arr, n.tags);

    var pn = Ꮡn;
    (pn.val, (pn.Value).next) = (10, Ꮡ(new node(val: pn.val)));
    ((pn.Value).val, pn.next.val) = ((pn.Value).next.val, (pn.val));
    fmt.Println("pointer", pn.val, pn.next.val);

    ж<node> head = default;
    for (nint vᴛ1 = 1; vᴛ1 <= 3; vᴛ1++) {
        ref var v = ref heap<nint>(out var Ꮡv);
        v = vᴛ1;
        head = Ꮡ(new node(val: v, next: head));
        vᴛ1 = v;
    }
    ж<node> prev = default;
    for (var cur = head; cur != nil; ) {
        (cur.next, prev, cur) = (prev, cur, cur.next);
    }
    for (var cur = prev; cur != nil; cur = cur.next) {
        fmt.Print(cur.val, " ");
    }
    fmt.Println("reversed");
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static void panics() {
    var a = slice<nint>([1, 2]);
    nint i = 9;
    nint zero = 0;
    any e = textˢ;
    ж<nint> none = default;
    var p = @new<nint>();
    nint y = 2;

    var aʗ1 = a;
    var pʗ1 = p;
    @try("index", [GoFunc("panics.func1")] () => {
        (pʗ1.Value, y) = (5, aʗ1[i]);
    });
    fmt.Println(p.Value, y);
    var noneʗ1 = none;
    var pʗ2 = p;
    @try("nil pointer", [GoFunc("panics.func2")] () => {
        (pʗ2.Value, y) = (5, noneʗ1.Value);
    });
    fmt.Println(p.Value, y);
    var eʗ1 = e;
    var pʗ3 = p;
    @try("assertion", [GoFunc("panics.func3")] () => {
        (pʗ3.Value, y) = (5, eʗ1._<nint>());
    });
    fmt.Println(p.Value, y);
    var pʗ4 = p;
    @try("division", [GoFunc("panics.func4")] () => {
        (y, pʗ4.Value) = (5, 7 / zero);
    });
    fmt.Println(p.Value, y);
    var aʗ2 = a;
    var pʗ5 = p;
    @try("index value", [GoFunc("panics.func5")] () => {
        (pʗ5.Value, y) = (5, quo(quo(y, aʗ2[zero * i]), zero));
    });
    fmt.Println(p.Value, y);
    var aʗ3 = a;
    var pʗ6 = p;
    @try("plain", [GoFunc("panics.func6")] () => {
        (pʗ6.Value, y) = (5, aʗ3[i]);
    });
    fmt.Println(p.Value, y);
}

internal static void single() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    var s = slice<nint>([1, 2]);
    var m = new map<@string, nint>{};
    var n = new node();
    var p = Ꮡx;
    uint8 f8 = 250;
    @string text = default;
    error err = default;
    x = 2;
    p.Value += 3;
    x++;
    p.Value--;
    f8 += 10;
    f8++;
    s[1] <<= 3;
    s[0] = 7;
    m["k"]++;
    m["k"] += 2;
    n.val -= 4;
    n.arr[2] |= (nint)(6);
    text += "ab"u8;
    s = append(s, (x));
    err = fmt.Errorf("e%d"u8, x);
    fmt.Println("single", x, f8, s, m, n.val, n.arr.Clone(), text, err);

    nint v = 0;
    var ok = false;
    (v, ok) = m["k", ꟷ];
    fmt.Println("comma ok", v, ok);
    any e = (nint)5;
    (s[0], ok) = e._<nint>(ᐧ);
    fmt.Println("assertion", s, ok);
}

internal static void loops() {
    nint k = 0;
    nint v = 0;
    var s = slice<nint>([4, 5, 6]);
    node n = new();
    foreach (var (iᴛ1, vᴛ1) in range(s)) {
        k = iᴛ1;
        v = vᴛ1;

    }
    fmt.Println("range", k, v);
    foreach (var (iᴛ2, vᴛ2) in range(s)) {
        n.val = iᴛ2;
        n.arr[1] = vᴛ2;

    }
    foreach (var iᴛ3 in range(3)) {
        s[0] = iᴛ3;
    }
    fmt.Println("range targets", n.val, n.arr, s);
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ4 in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("loops.func1")] (Func<nint, bool> yield) => {
        _ = yield(8) && yield(9);
    }, loopᴛ1)) {
        k = iᴛ4;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    fmt.Println("range func", k);

    var ch = new channel<nint>(3);
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    ch.ᐸꟷ(3);
    var ok = false;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out k): {
        break;
    }}
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out s[1], out ok): {
        break;
    }}
    (v, ok) = ᐸꟷ(ch, ꟷ);
    fmt.Println("receive", k, s, v, ok);
}

internal static partial void closures() {
    ref var a = ref heap<nint>(out var Ꮡa);
    a = 1;
    nint b = 2;
    var pa = Ꮡa;
    [GoFunc("closures.func1")] void flip() {
        (Ꮡa.Value, b) = (b, Ꮡa.Value);
    }
    flip();
    fmt.Println("closure", a, b, pa.Value);
    func([GoFunc("closures.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("closures.func2.1")] () => {
            (Ꮡa.Value, b) = (b, Ꮡa.Value);
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("defer", a, b, pa.Value);
}

internal static void main() {
    variables();
    elements();
    fields();
    panics();
    single();
    loops();
    closures();

    nint x = 1;
    nint y = 2;
    swap(ref x, ref y);
    swapPlain(ref x, ref y);
    swapAny(ref x, ref y);
    @string s = "s";
    @string t = "t";
    swapAny(ref s, ref t);
    fmt.Println("swaps", x, y, s, t);
}

} // end main_package
