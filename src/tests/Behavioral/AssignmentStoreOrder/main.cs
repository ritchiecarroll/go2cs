namespace go;

using fmt = fmt_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct point {
    internal nint x, y;
}

partial struct counter {
    internal nint n;
}

internal static nint inc(this ref counter c) {
    c.n++;
    return c.n;
}

internal static nint bump(ref nint p) {
    p += 10;
    return p;
}

internal static partial void reuseInt() {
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

internal static partial void reuseString() {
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
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("reuseOther.func4")] nint call() {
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

internal static partial (nint res, error err) reuseResult(nint n) { nint res = default; error err = default; GoFrame ᒐ = default; try {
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

internal static partial void blankTargets() {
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
    (_, xs[0]) = (get(), 9);
    (n, _, xs[1]) = (7, get(), see());
    fmt.Println("blank and element", n, seen, xs);
}

internal static nint calls;

internal static nint count() {
    calls++;
    return calls;
}

[GoLazy] partial class lazyᴛatPackageLevel { internal static Func<@string> atPackageLevel = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] () => {
    nint a = 1;
    [GoFunc("init.func1.1")] nint up() {
        a++;
        return a;
    }
    (a, nint b) = (up(), up());
    return fmt.Sprint("package level ", a, b);
}; }

internal static nint /*sum*/ total(slice<nint> xs) {
    nint sum = default;

    foreach (var (_, x) in range(xs)) {
        sum += x;
    }
    return sum;
}

internal static partial void reachedByAddress() {
    ref var c = ref heap<counter>(new counter(1), out var Ꮡc);
    var inc = Ꮡc.inc;
    (c, nint n) = (new counter(10), inc());
    fmt.Println("method value", c, n);
    var arr = array<nint>([1, 2, 3]);
    var window = arr[..];
    (var arrᴛ1, nint sum) = (array<nint>([7, 8, 9]), total(window));
    arr.Assign(arrᴛ1);
    fmt.Println("array slice", arr, sum, window);
}

internal static partial (nint res, error err) resultAfterPanic(nint n) { nint res = default; error err = default; GoFrame ᒐ = default; try {
    [GoFunc("resultAfterPanic.func1")] nint fail() {
        throw panic("late");
    }
    defer([GoFunc("resultAfterPanic.func2")] () => {
        recover();
    }, ref ᒐ);
    res = n;
    (res, nint extra) = (n * 2, fail());
    (res, err) = (res, fmt.Errorf("%d"u8, extra));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (res, err); }

internal static partial (T, bool) first<T>(slice<T> xs, T want, Func<T> next) {
    want = want.ΔCopy();

    ref var cur = ref heap<T>(xs[0].ΔCopy(), out var Ꮡcur);
    [GoFunc("first[...].func1")] bool matches() => AreEqual(Ꮡcur.ValueSlot, want);
    (var curᴛ1, var matched) = (next(), matches());
    assign(ref cur, curᴛ1);
    return (cur.ΔCopy(), matched);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static partial void moreTypes() {
    uint8 small = 250;
    [GoFunc("moreTypes.func1")] uint8 step() {
        small += 3;
        return small;
    }
    (small, var b, var c, var d, var e, var f, var g, var h, var i) = (step(), step(), step(), step(), step(), step(), step(), step(), step());
    fmt.Println("nine", small, b, c, d, e, f, g, h, i);
    ref var err = ref heap<error>(out var Ꮡerr);

    err = fmt.Errorf("start"u8);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("moreTypes.func2")] @string text() => Ꮡerr.ValueSlot.Error();
    (err, @string was) = (default, text());
    fmt.Println("nil error", err, was);
    ref var v = ref heap<any>(out var Ꮡv);
    v = (nint)1;
    [GoFunc("moreTypes.func3")] any get() => Ꮡv.ValueSlot;
    (v, var old) = (textˢ, get());
    fmt.Println("any", v, old);
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["k"] = 1}, out var Ꮡm);
    [GoFunc("moreTypes.func4")] nint look() => Ꮡm.ValueSlot["k"];
    (m, nint k) = (new map<@string, nint>{["k"] = 2}, look());
    fmt.Println("map", m, k);
    var (ᴛ1, ᴛ2) = first(slice<@string>(["q"]), (@string)"q", [GoFunc("moreTypes.func5")] @string () => "w");
    fmt.Println(ᴛ1, ᴛ2);
}

internal static partial void inLoops() {
    foreach (var i in range(2)) {
        @string s = fmt.Sprint(i);
        [GoFunc("inLoops.func1")] @string add() {
            s += "-"u8;
            return s;
        }
        (s, @string t) = (add(), add());
        var addʗ1 = add;
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLoops.func2")] () => {
            var evalᴛ1 = addʗ1();
            @string sΔ1 = s + "in"u8;
            @string u = evalᴛ1;
            fmt.Println("shadowed", sΔ1, u);
        })();
        fmt.Println("loop", s, t);
    }
    nint depth = 1;
    ref var down = ref heap<Func<nint, nint>>(out var Ꮡdown);
    down = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLoops.func3")] (nint n) => {
        if (n == 0) {
            return depth;
        }
        nint depthΔ1 = n;
        nint below = Ꮡdown.ValueSlot(n - 1);
        return depthΔ1 * 10 + below;
    };
    (depth, nint r) = (down(1), down(2));
    fmt.Println("recursive", depth, r);
}

internal static partial void variadic(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    [GoFunc("variadic.func1")] nint see() => xs[0];
    (xs, nint x) = (slice<nint>([5]), see());
    var evalᴛ1 = see();
    fmt.Println("variadic", xs, x, evalᴛ1);
}

internal static partial void variadicLiterals() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variadicLiterals.func1")] void lit(nint n, params ꓸꓸꓸstring xsʗp) {
        var xs = xsʗp.slice();
        [GoFunc("variadicLiterals.func1.1")] void add() {
            xs = append(xs, (@string)"x");
        }
        add();
        (xs, nint size) = (xs[1..], len(xs));
        add();
        fmt.Println("variadic literal", n, xs, size);
    }
    lit(1, "p", "q");
    ((Actionꓸꓸꓸ<nint>)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("variadicLiterals.func2")] (params ꓸꓸꓸnint xsʗp) => {
        var xs = xsʗp.slice();
        [GoFunc("variadicLiterals.func2.1")] nint see() => xs[0];
        (xs, nint x) = (slice<nint>([5]), see());
        fmt.Println("called in place", xs, x);
    }))(1, 2);
}

internal static partial void laterTargets() {
    var x = slice<nint>([1, 2, 3]);
    var xʗ1 = x;
    [GoFunc("laterTargets.func1")] nint at() => xʗ1[0];
    (x[0], x[at()]) = (2, 50);
    fmt.Println("call in a later index", x);
    var xʗ2 = x;
    func([GoFunc("laterTargets.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("laterTargets.func2.1")] () => {
            recover();
        }, ref ᒐ);
        slice<slice<nint>> none = default;
        (xʗ2[0], none[len(xʗ2)][0]) = (100, 200);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("panic in a later index", x);
}

partial struct node {
    internal nint val;
    internal ж<node> next;
}

internal static void readBack() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
    (x, nint a) = (2, p.Value);
    fmt.Println("dereference", x, a, p.Value);
    ref var n = ref heap<node>(new node(val: 1), out var Ꮡn);
    var q = Ꮡn;
    (n, nint b) = (new node(val: 5), q.val);
    fmt.Println("field", n.val, b, q.val);
    ref var arr = ref heap<array<byte>>(array<byte>([(byte)'a', (byte)'b', (byte)'c']), out var Ꮡarr);
    var (view, whole) = (arr[..], Ꮡarr);
    (var arrᴛ1, var c) = (array<byte>([(byte)'d', (byte)'e', (byte)'f']), view[1]);
    arr.Assign(arrᴛ1);
    (var arrᴛ2, var d) = (array<byte>([(byte)'g', (byte)'h', (byte)'i']), whole.Value[2]);
    arr.Assign(arrᴛ2);
    (var arrᴛ3, @string s) = (array<byte>([(byte)'j', (byte)'k', (byte)'l']), (@string)view);
    arr.Assign(arrᴛ3);
    (var arrᴛ4, var copied) = (array<byte>([(byte)'m', (byte)'n', (byte)'o']), new array<byte>(view, 3));
    arr.Assign(arrᴛ4);
    fmt.Println("elements", (@string)(arr[..]), (@string)c, (@string)d, s, (@string)(copied[..]));
    ref var list = ref heap<ж<node>>(Ꮡ(new node(1, nil)), out var Ꮡlist);
    var head = Ꮡlist;
    (list, nint v) = (Ꮡ(new node(2, list)), (head.ValueSlot).val);
    fmt.Println("list", list.val, list.next.val, v);
    var pp = Ꮡp;
    ref var y = ref heap<nint>(9, out var Ꮡy);
    (p, nint e) = (Ꮡy, (pp.ValueSlot).Value);
    fmt.Println("pointer", p.Value, e);
    (x, _) = (7, head.ValueSlot);
    fmt.Println("blank", x);
}

internal static nint read(ref nint p) { return p; }

partial struct inner {
    internal nint n;
    internal array<byte> tags = new(3);
}

internal static nint bump⁔(/*this*/ ref inner i) {
    i.n++;
    return i.n;
}

partial struct outer {
    internal inner @in;
    internal array<inner> all = new(2, () => new());
}

internal static partial void readBackPart() {
    ref var n = ref heap<node>(new node(val: 1), out var Ꮡn);
    var p = Ꮡn.Ꮡval;
    (n, nint a) = (new node(val: 2), p.Value);
    fmt.Println("field", n.val, a);
    (n, nint b) = (new node(val: 3), read(ref (p).DerefOrNull()));
    fmt.Println("field through a call", n.val, b);
    ref var i = ref heap<inner>(new inner(4, array<byte>([(byte)'a', (byte)'b', (byte)'c'])), out var Ꮡi);
    var (tags, view) = (Ꮡi.Ꮡtags, i.tags[..]);
    (var iᴛ1, var c) = (new inner(5, array<byte>([(byte)'d', (byte)'e', (byte)'f'])), tags.Value[1]);
    i.AssignFrom(iᴛ1);
    (var iᴛ2, var d) = (new inner(6, array<byte>([(byte)'g', (byte)'h', (byte)'i'])), view[2]);
    i.AssignFrom(iᴛ2);
    (var iᴛ3, @string s) = (new inner(7, array<byte>([(byte)'j', (byte)'k', (byte)'l'])), (@string)view);
    i.AssignFrom(iᴛ3);
    fmt.Println("array field", i.n, (@string)c, (@string)d, s, (@string)(i.tags[..]));
    ref var o = ref heap<outer>(new outer(@in: new inner(n: 8), all: array<inner>([new(n: 9), new(n: 10)])), out var Ꮡo);
    var deep = Ꮡo.Ꮡin.at(inner.Ꮡtags, 0);
    var elem = Ꮡo.at(outer.Ꮡall, 1).Ꮡn;
    var bump = Ꮡo.at(outer.Ꮡall, 0).bump;
    (var oᴛ1, var e) = (new outer(@in: new inner(n: 11, tags: array<byte>(3, [(byte)'m']))), deep.Value);
    o.AssignFrom(oᴛ1);
    (var oᴛ2, nint f) = (new outer(all: array<inner>([new(n: 12), new(n: 13)])), elem.Value);
    o.AssignFrom(oᴛ2);
    (var oᴛ3, nint g) = (new outer(all: array<inner>([new(n: 14), new(n: 15)])), bump());
    o.AssignFrom(oᴛ3);
    fmt.Println("deeper", o, e, f, g);
}

internal static void builtins() {
    var buf = array<byte>([(byte)'m', (byte)'n', (byte)'o', (byte)'p']);
    var whole = buf[..];
    (var bufᴛ1, var a) = (array<byte>([(byte)'q', (byte)'r', (byte)'s', (byte)'t']), appendꓸꓸꓸ(slice<byte>(default), whole));
    buf.Assign(bufᴛ1);
    fmt.Println("append", (@string)(buf[..]), (@string)a);
    (var bufᴛ2, var b) = (array<byte>([(byte)'u', (byte)'v', (byte)'w', (byte)'x']), append(whole[..1], (byte)'!'));
    buf.Assign(bufᴛ2);
    fmt.Println("append in place", (@string)(buf[..]), len(b));
    (var bufᴛ3, nint c) = (array<byte>([(byte)'a', (byte)'b', (byte)'c', (byte)'d']), copy(whole, "zz"u8));
    buf.Assign(bufᴛ3);
    fmt.Println("copy to", (@string)(buf[..]), c);
    var to = new slice<byte>(4);
    (var bufᴛ4, nint d) = (array<byte>([(byte)'e', (byte)'f', (byte)'g', (byte)'h']), copy(to, whole));
    buf.Assign(bufᴛ4);
    fmt.Println("copy from", (@string)(buf[..]), d, (@string)to);
}

internal static partial void throughCore<S, P, B, Q>(Q q, Func<slice<byte>, (S, B)> cast, /*func([3])*/ Func<ж<array<byte>>, P> at)
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
    where P : /* ~*[3]byte */ ICorePointer<P, array<byte>>
    where B : /* []byte | string */ IByteSeq<B, byte>, new()
    where Q : /* ~*int */ ICorePointer<Q, nint>
{
    ref var arr = ref heap<array<byte>>(array<byte>([(byte)'a', (byte)'b', (byte)'c']), out var Ꮡarr);
    var (view, text) = cast(arr[..]);
    var whole = at(Ꮡarr);
    (var arrᴛ1, var c) = (array<byte>([(byte)'d', (byte)'e', (byte)'f']), view[1]);
    arr.Assign(arrᴛ1);
    (var arrᴛ2, var d) = (array<byte>([(byte)'g', (byte)'h', (byte)'i']), whole.Value[2]);
    arr.Assign(arrᴛ2);
    (var arrᴛ3, @string s) = (array<byte>([(byte)'j', (byte)'k', (byte)'l']), (@string)new slice<byte>(view));
    arr.Assign(arrᴛ3);
    (var arrᴛ4, var e) = (array<byte>([(byte)'m', (byte)'n', (byte)'o']), text[0]);
    arr.Assign(arrᴛ4);
    (var arrᴛ5, @string t) = (array<byte>([(byte)'p', (byte)'q', (byte)'r']), text.ToGoString());
    arr.Assign(arrᴛ5);
    fmt.Println("type parameters", (@string)(arr[..]), (@string)c, (@string)d, s, (@string)e, t, q.Value);
}

internal static void arrayCores<A>(A arrʗp, A next, A last)
    where A : /* ~[3]byte */ IArray<byte>, new()
{
    ref var arr = ref heap(arrʗp.ΔCopy(), out var Ꮡarr);

    var (view, p) = (arr[..], Ꮡarr.at<byte>(2));
    (var arrᴛ1, var c) = (next.ΔCopy(), view[1]);
    assign(ref arr, arrᴛ1);
    (var arrᴛ2, var d) = (last.ΔCopy(), p.Value);
    assign(ref arr, arrᴛ2);
    fmt.Println("array type parameter", (@string)(arr[..]), (@string)c, (@string)d);
}

internal static partial void main() {
    reuseInt();
    reuseAddress();
    reuseString();
    reuseOther();
    var (ᴛ3, ᴛ4) = reuseResult(3);
    fmt.Println(ᴛ3, ᴛ4);
    blankTargets();
    (calls, _) = (count(), count());
    var evalᴛ1 = atPackageLevel();
    fmt.Println(calls, evalᴛ1);
    reachedByAddress();
    var (ᴛ5, ᴛ6) = resultAfterPanic(3);
    fmt.Println(ᴛ5, ᴛ6);
    moreTypes();
    inLoops();
    variadic(1, 2);
    variadicLiterals();
    laterTargets();
    readBack();
    readBackPart();
    builtins();
    ref var one = ref heap<nint>(1, out var Ꮡone);
    throughCore(Ꮡone, [GoFunc("main.func1")] (slice<byte>, slice<byte>) (slice<byte> b) => (b, b), [GoFunc("main.func2")] [return: GoSigDims("func()([3])")] ж<array<byte>> ([GoArrayDims(3)] ж<array<byte>> p) => p);
    arrayCores(array<byte>([(byte)'a', (byte)'b', (byte)'c']), array<byte>([(byte)'g', (byte)'h', (byte)'i']), array<byte>([(byte)'d', (byte)'e', (byte)'f']));
    blanks();
}

} // end main_package
