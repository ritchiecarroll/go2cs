namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

partial struct point {
    internal nint x, y;
}

partial struct stack {
    internal slice<nint> items;
    internal ж<point> top;
}

internal static nint /*v*/ pop(this ref stack s) {
    nint v = default;

    (v, s.items) = (s.items[len(s.items) - 1], s.items.slice(0, len(s.items) - 1));
    return v;
}

internal static @string /*msg*/ recovered(Action f) { @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        msg = fmt.Sprint(recover());
    }, ref ᒐ);
    f();
    msg = "no panic";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static nint bump(ref nint p) {
    p += 10;
    return p;
}

internal static void reuseInt() {
    nint x = 0;
    [GoFunc("reuseInt.func1")] nint next() {
        x++;
        return x;
    }
    (x, nint y) = (next(), next());
    fmt.Println("both calls", x, y);
    (x, nint z) = (100, next());
    fmt.Println("later call reads the old value", x, z);
    (x, nint a, nint b) = (next(), next(), next());
    fmt.Println("three", x, a, b);
    nint w = next();
    x = 5;
    fmt.Println("reused last", w, x);
    (x, var d) = (next() * 2, x > 0 && next() > 0);
    fmt.Println("inside an expression", x, d);
}

internal static void reuseAddress() {
    ref var n = ref heap<nint>(1, out var Ꮡn);
    var p = Ꮡn;
    (n, nint m) = (50, bump(ref (p).DerefOrNull()));
    fmt.Println("through a pointer", n, m);
    (n, nint k) = (bump(ref n), bump(ref n));
    fmt.Println("address in the call", n, k);
}

internal static void reuseString() {
    @string s = "a";
    [GoFunc("reuseString.func1")] @string add() {
        s += "b"u8;
        return s;
    }
    (s, @string t) = (add(), add());
    fmt.Println("strings", s, t);
    (s, nint n) = ("new", len(add()));
    fmt.Println("literal then call", s, n);
    n = len(add());
    @string u = "lit";
    fmt.Println("int then literal", n, u, s);
    (s, var first) = (s[1..], s[0]);
    fmt.Println("shift", s, (@string)first);
    @string head = s[..1];
    s = strings.ToUpper(s);
    fmt.Println("split", head, s);
    (s, @string rest) = (strings.TrimSpace(s), s + "!");
    fmt.Println("plain read", s, rest);
}

internal static partial void reuseOther() {
    ref var err = ref heap<error>(out var Ꮡerr);
    [GoFunc("reuseOther.func1")] bool check() => Ꮡerr.ValueSlot == nil;
    (err, var ok) = (fmt.Errorf("bad"u8), check());
    fmt.Println("error", err, ok);
    var f = 1.5D;
    [GoFunc("reuseOther.func2")] float64 @double() {
        f *= 2D;
        return f;
    }
    (f, var g) = (@double(), @double());
    fmt.Println("float", f, g);
    ref var pt = ref heap<point>(new point(1, 2), out var Ꮡpt);
    [GoFunc("reuseOther.func3")] point move() {
        Ꮡpt.Value.x++;
        return Ꮡpt.Value;
    }
    (pt, var old) = (move(), move());
    fmt.Println("struct", pt, old);
    ref var fn = ref heap<Func<nint>>(out var Ꮡfn);
    [GoFunc("reuseOther.func4")] nint call() {
        if (Ꮡfn.ValueSlot == nil) {
            return -1;
        }
        return Ꮡfn.ValueSlot();
    }
    (fn, nint r) = ([GoFunc("reuseOther.func5")] nint () => 7, call());
    fmt.Println("func", fn(), r);
    nint i = 1;
    [GoFunc("reuseOther.func6")] nint get() => i;
    (i, Func<@string> h, nint j) = (9, [GoFunc("reuseOther.func7")] @string () => "h", get());
    var evalᴛ1 = h();
    fmt.Println("func in the middle", i, evalᴛ1, j);
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("reuseOther.func8")] () => {
        cʗ1.ᐸꟷ(i);
    });
    (i, nint v) = (20, ᐸꟷ(c));
    fmt.Println("receive", i, v);
}

internal static (nint res, error err) reuseResult(nint n) { nint res = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("reuseResult.func1")] () => {
        fmt.Println("deferred sees", res);
    }, ref ᒐ);
    [GoFunc("reuseResult.func2")] nint fail() {
        throw panic("late");
    }
    defer([GoFunc("reuseResult.func3")] () => {
        recover();
    }, ref ᒐ);
    res = n;
    (res, nint extra) = (n * 2, fail());
    var evalᴛ1 = fmt.Errorf("%d"u8, extra);
    (res, err) = (res, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (res, err); }

internal static void blankTargets() {
    nint n = 1;
    [GoFunc("blankTargets.func1")] nint get() => n;
    (n, _) = (5, get());
    nint seen = 0;
    [GoFunc("blankTargets.func2")] nint see() {
        seen = n;
        return n;
    }
    (n, _) = (6, see());
    fmt.Println("blank", n, seen);
    var xs = slice<nint>([1, 2]);
    _ = get();
    xs[0] = 9;
    (n, _, xs[1]) = (7, get(), see());
    fmt.Println("blank and element", n, seen, xs);
}

internal static nint counter;

internal static nint count() {
    counter++;
    return counter;
}

[GoLazy] partial class lazyᴛatPackageLevel { internal static Func<@string> atPackageLevel = [GoFunc("init.func1")] () => {
    nint a = 1;
    [GoFunc("init.func1.1")] nint up() {
        a++;
        return a;
    }
    (a, nint b) = (up(), up());
    return fmt.Sprint("package level ", a, b);
}; }

internal static void storesInOrder() {
    var x = slice<nint>([1, 2, 3]);
    var xʗ1 = x;
    fmt.Println(recovered([GoFunc("storesInOrder.func1")] () => {
        xʗ1[1] = 4;
        xʗ1[3] = 5;
    }), x);
    var xʗ2 = x;
    fmt.Println(recovered([GoFunc("storesInOrder.func2")] () => {
        (xʗ2[3], xʗ2[0]) = (6, 7);
    }), x);
    nint i = 0;
    var xʗ3 = x;
    fmt.Println(recovered([GoFunc("storesInOrder.func3")] () => {
        i = 9;
        xʗ3[5] = 9;
    }), i);
    ж<point> p = default;
    var pʗ1 = p;
    var xʗ4 = x;
    fmt.Println(recovered([GoFunc("storesInOrder.func4")] () => {
        xʗ4[2] = 8;
        pʗ1.x = 1;
    }), x);
    map<@string, nint> m = default;
    var ok = false;
    var mʗ1 = m;
    fmt.Println(recovered([GoFunc("storesInOrder.func5")] () => {
        ok = true;
        mʗ1["k"] = 1;
    }), ok);
    var q = Ꮡ(new point(1, 2));
    var pʗ2 = p;
    var qʗ1 = q;
    fmt.Println(recovered([GoFunc("storesInOrder.func6")] () => {
        qʗ1.x = 10;
        qʗ1.y = 20;
        pʗ2.y = 30;
    }), q.Value);
    @string s = "old";
    var xʗ5 = x;
    fmt.Println(recovered([GoFunc("storesInOrder.func7")] () => {
        s = "new";
        xʗ5[4] = 0;
    }), s);
    ref var arr = ref heap(new array<nint>(3), out var Ꮡarr);
    nint at = 3;
    fmt.Println(recovered([GoFunc("storesInOrder.func8")] () => {
        Ꮡarr.Value[0] = 1;
        Ꮡarr.Value[at] = 1;
    }), arr.Clone());
}

internal static void stillSimultaneous() {
    nint a = 1;
    nint b = 2;
    (a, b) = (b, a);
    var xs = slice<nint>([1, 2, 3]);
    (xs[0], xs[2]) = (xs[2], xs[0]);
    nint i = 0;
    (i, xs[i]) = (1, 20);
    var st = Ꮡ(new stack(items: [1, 2, 3], top: Ꮡ(new point(1, 2))));
    fmt.Println(a, b, xs, i, st.pop(), st.pop(), st.items);
    (st.top.x, st.top.y) = (st.top.y, st.top.x);
    (st.top, st.top.x) = (Ꮡ(new point(7, 7)), 99);
    fmt.Println(st.top.Value);
    [GoFunc("stillSimultaneous.func1")] nint fib(nint n) {
        nint p = 0;
        nint q = 1;
        for (; n > 0; n--) {
            (p, q) = (q, p + q);
        }
        return p;
    }
    fmt.Println(fib(20));
}

internal static partial void main() {
    reuseInt();
    reuseAddress();
    reuseString();
    reuseOther();
    var (ᴛ1, ᴛ2) = reuseResult(3);
    fmt.Println(ᴛ1, ᴛ2);
    blankTargets();
    (counter, _) = (count(), count());
    var evalᴛ1 = atPackageLevel();
    fmt.Println(counter, evalᴛ1);
    storesInOrder();
    stillSimultaneous();
}

} // end main_package
