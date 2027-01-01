namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct cell {
    internal nint n;
}

partial struct pair {
    internal cell c;
    internal array<nint> k = new(3);
}

partial struct outer {
    /*embed*/ internal pair pair;
    internal @string name;
}

partial struct named /*[2]nint*/;

partial struct box {
    internal named v;
}

partial struct printer /*num:nint*/;

partial interface shower {
    void with(nint n);
}

partial interface shape {
    Action next();
}

internal static nint bump(ref nint p, nint n) {
    p += n;
    return p;
}

internal static nint whole(ref cell c, nint n) {
    c.n += n;
    return c.n;
}

internal static nint total(ref array<nint> p, nint n) {
    p[1] += n;
    return p[0] + p[1];
}

internal static T swap<T>(ref T p, T v) {
    var old = p.ΔCopy();
    assign(ref p, v);
    return old;
}

internal static Action pick(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("pick.func1")] () => {
        fmt.Println("  pick", n);
    };
}

internal static Func<error> pickErr(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("pickErr.func1")] () => {
        fmt.Println("  pickErr", n);
        return default;
    };
}
internal static Action<nint> pickArg(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("pickArg.func1")] (nint a) => {
        fmt.Println("  pickArg", n, a);
    };
}
internal static Actionꓸꓸꓸ<nint> pickMany(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("pickMany.func1")] (params ꓸꓸꓸnint aʗp) => {
        var a = aʗp.slice();
        fmt.Println("  pickMany", n, a);
    };
}

internal static printer pickPrinter(ref nint p) {
    p += 5;
    return (printer)(p);
}

internal static ж<cell> pickCell(ref nint p) {
    p += 5;
    return Ꮡ(new cell(p));
}

internal static shower pickShower(ref nint p) {
    p += 5;
    return ((printer)(p));
}

internal static Action first(slice<nint> s) {
    s[0] += 5;
    nint n = s[0];
    return [GoFunc("first.func1")] () => {
        fmt.Println("  first", n);
    };
}

internal static ж<nint> kept;

internal static Action keep(ж<nint> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    kept = Ꮡp;
    p += 5;
    return [GoFunc("keep.func1")] () => {
        fmt.Println("  keep", Ꮡp.Value);
    };
}

internal static nint hold(ж<nint> Ꮡp, nint n) {
    ref var p = ref Ꮡp.DerefOrNull();

    kept = Ꮡp;
    p += n;
    return p;
}

internal static Action next⁔(/*this*/ ref cell c) {
    c.n += 4;
    nint n = c.n;
    return [GoFunc("(*cell).next.func1")] () => {
        fmt.Println("  next", n);
    };
}

internal static printer more⁔(/*this*/ ref cell c) {
    c.n += 4;
    return (printer)c.n;
}

internal static void close⁔(/*this*/ ref cell c) { fmt.Println("  close", c.n); }
internal static void show⁔(/*this*/ printer p) { fmt.Println("  show", (nint)p); }
internal static void with⁔(/*this*/ printer p, nint n) { fmt.Println("  with", (nint)p, n); }

internal static nint at(nint n) { return n; }
internal static void show(nint n) { fmt.Println("  show", n); }

internal static void many(@string what, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    fmt.Println("  many", what, n);
}

internal static nint field() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(show, bump(ref x.n, 7), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint nested() { GoFrame ᒐ = default; try {
    var x = new outer();
    defer(show, bump(ref x.c.n, 7) + bump(ref x.k[1], 2) + bump(ref x.k[at(0)], 3), ref ᒐ);
    return x.c.n + 100 * x.k[1] + 10000 * x.k[0];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint parameter(cell x) { GoFrame ᒐ = default; try {
    defer(show, bump(ref x.n, 7), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static cell /*x*/ result() { cell x = default; GoFrame ᒐ = default; try {
    defer(show, bump(ref x.n, 7), ref ᒐ);
    x = new cell(x.n + 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return x; }

internal static nint receiver⁔(/*this*/ cell c) { GoFrame ᒐ = default; try {
    defer(show, bump(ref c.n, 7), ref ᒐ);
    return c.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint element() { GoFrame ᒐ = default; try {
    var b = array<nint>([1, 2]);
    defer(show, bump(ref b[at(1)], 7), ref ᒐ);
    return b[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint elementField() { GoFrame ᒐ = default; try {
    var b = new pair[]{}.array(2, () => new());
    nint i = 1;
    defer(show, bump(ref b[i].k[at(1)], 7), ref ᒐ);
    i = 0;
    return b[1].k[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint pointer(ref cell p) { GoFrame ᒐ = default; try {
    defer(show, bump(ref builtin.nonnil(ref p).n, 7), ref ᒐ);
    return p.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint pointerElement(ref pair p) { GoFrame ᒐ = default; try {
    defer(show, bump(ref builtin.nonnil(ref p).k[at(1)], 7), ref ᒐ);
    return p.k[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint pointerArray(ref array<nint> p) { GoFrame ᒐ = default; try {
    defer(show, bump(ref builtin.nonnil(ref p)[at(1)], 7), ref ᒐ);
    return p[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint pointerReceiver⁔(/*this*/ ж<cell> Ꮡc) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    defer(show, bump(ref (Ꮡc.Ꮡn).DerefOrNull(), 7), ref ᒐ);
    return c.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint localPointer() { GoFrame ᒐ = default; try {
    var p = Ꮡ(new cell(1));
    defer(show, bump(ref (p.Ꮡn).DerefOrNull(), 7), ref ᒐ);
    return p.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint Δslice() { GoFrame ᒐ = default; try {
    var b = slice<cell>([new(1), new(2)]);
    defer(show, bump(ref b[at(1)].n, 7), ref ᒐ);
    return b[1].n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static readonly ж<pair> Ꮡglobal = new StaticBox<pair>(new pair());
internal static ref pair global => ref ((StaticBox<pair>)Ꮡglobal).ValueSlot;

internal static nint ofGlobal() { GoFrame ᒐ = default; try {
    defer(show, bump(ref (Ꮡglobal.Ꮡc.Ꮡn).DerefOrNull(), 7) + bump(ref (Ꮡglobal.at(pair.Ꮡk, at(1))).DerefOrNull(), 3), ref ᒐ);
    return global.c.n * 10 + global.k[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint closureVariable() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    [GoFunc("closureVariable.func1")] void add() {
        x.n++;
    }
    defer(show, bump(ref x.n, 7), ref ᒐ);
    add();
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint /*r*/ insideClosure() {
    nint r = default;

    func([GoFunc("insideClosure.func1")] () => { GoFrame ᒐ = default; try {
        ref var x = ref heap<cell>(new cell(1), out var Ꮡx);
        defer(show, bump(ref (Ꮡx.Ꮡn).DerefOrNull(), 7), ref ᒐ);
        r = x.n;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return r;
}

internal static nint variable() { GoFrame ᒐ = default; try {
    nint x = 1;
    defer(show, bump(ref x, 7), ref ᒐ);
    return x;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint wholeStruct() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(show, whole(ref x, 7), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint converted() { GoFrame ᒐ = default; try {
    var x = new box();
    var ᴛ1 = x.v.Value;
    defer(show, total(ref ᴛ1, 7), ref ᒐ);
    return x.v[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint generic() { GoFrame ᒐ = default; try {
    var x = new pair();
    defer(show, swap(ref x.k[1], 9), ref ᒐ);
    return x.k[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint boxed() { GoFrame ᒐ = default; try {
    ref var x = ref heap<pair>(new pair(), out var Ꮡx);
    defer(show, hold(Ꮡx.Ꮡc.Ꮡn, 7) + bump(ref (Ꮡx.at(pair.Ꮡk, 2)).DerefOrNull(), 2), ref ᒐ);
    kept.Value++;
    return x.c.n * 10 + x.k[2];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint loop() { GoFrame ᒐ = default; try {
    nint sum = 0;
    for (nint i = 0; i < 3; i++) {
        var x = new pair();
        defer(show, bump(ref x.k[i % 2], i + 1), ref ᒐ);
        sum += x.k[0] * 10 + x.k[1];
    }
    return sum;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint calleeForms(shower s) { GoFrame ᒐ = default; try {
    var x = new pair();
    ref var y = ref heap<cell>(new cell(1), out var Ꮡy);
    defer([GoFunc("calleeForms.func1")] (nint a, nint b) => {
        fmt.Println("  literal", a, b);
    }, bump(ref x.k[0], 4), bump(ref x.k[at(1)], 2), ref ᒐ);
    var evalᴛ1 = bump(ref x.k[0], 1);
    defer(s.with, evalᴛ1, ref ᒐ);
    defer(() => Ꮡy.Value.next(), ref ᒐ);
    defer((ᴛ1, ᴛ2) => many("variadic", ᴛ1, ᴛ2), bump(ref x.k[0], 1), x.k[0], ref ᒐ);
    defer(ᴛ1 => fmt.Println("  print", ᴛ1), bump(ref x.c.n, 6), ref ᒐ);
    defer([GoFunc("calleeForms.func2")] nint (nint n) => n, bump(ref x.k[2], 5), ref ᒐ);
    return x.k[0] * 1000 + x.k[1] * 100 + x.k[2] * 10 + x.c.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint builtins(map<nint, nint> m) { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer((ᴛ1, ᴛ2) => delete(ᴛ1, ᴛ2), m, bump(ref x.n, 7), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static @string /*r*/ nilPointer(ref cell p) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("nilPointer.func1")] () => {
        r = fmt.Sprint(recover() != nil);
    }, ref ᒐ);
    defer(show, bump(ref builtin.nonnil(ref p).n, 7), ref ᒐ);
    r = "no panic";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static partial nint function() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(pick(ref x.n), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionVariable() { GoFrame ᒐ = default; try {
    nint x = 1;
    defer(pick(ref x), ref ᒐ);
    return x;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionElement() { GoFrame ᒐ = default; try {
    var x = new nint[]{}.array(3);
    nint i = 1;
    defer(pick(ref x[i]), ref ᒐ);
    i++;
    return x[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionParameter(cell x) { GoFrame ᒐ = default; try {
    defer(pick(ref x.n), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial cell /*x*/ functionResult() { cell x = default; GoFrame ᒐ = default; try {
    defer(pick(ref x.n), ref ᒐ);
    x = new cell(x.n + 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return x; }

internal static partial nint functionPointer(ref cell p) { GoFrame ᒐ = default; try {
    defer(pick(ref builtin.nonnil(ref p).n), ref ᒐ);
    return p.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionError() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(ᴛ0 => ᴛ0(), pickErr(ref x.n), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionArgument() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(pickArg(ref x.n), bump(ref x.n, 2), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionMany() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), pickMany(ref x.n), 3, 4, ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionKept() { GoFrame ᒐ = default; try {
    ref var x = ref heap<pair>(new pair(), out var Ꮡx);
    defer(keep(Ꮡx.at(pair.Ꮡk, 2)), ref ᒐ);
    x.k[2]++;
    return x.k[2];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint functionSlice() { GoFrame ᒐ = default; try {
    ref var x = ref heap<pair>(new pair(), out var Ꮡx);
    defer(first(x.k[1..]), ref ᒐ);
    return x.k[1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint valueReceiver() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(ᴛ0 => ᴛ0.show(), pickPrinter(ref x.n), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint pointerResult() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(pickCell(ref x.n).close, ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint interfaceResult() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(pickShower(ref x.n).with, bump(ref x.n, 2), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint method() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(x.next(), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint methodOfField() { GoFrame ᒐ = default; try {
    var x = new outer();
    defer(x.c.next(), ref ᒐ);
    return x.c.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint methodOfElement() { GoFrame ᒐ = default; try {
    var x = new cell[]{}.array(2);
    defer(x[at(1)].next(), ref ᒐ);
    return x[1].n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint methodReceiver() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer((ᴛ0, ᴛ1) => ᴛ0.with(ᴛ1), x.more(), x.n, ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint methodInterface() { GoFrame ᒐ = default; try {
    ref var x = ref heap<cell>(new cell(1), out var Ꮡx);
    shape s = new cellжshape(Ꮡx);
    var sʗ1 = s;
    defer(sʗ1.next(), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint index() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    var calls = new map<nint, Action>{[6] = [GoFunc("index.func1")] () => {
        fmt.Println("  six");
    }, [1] = [GoFunc("index.func2")] () => {
        fmt.Println("  one");
    }};
    var callsʗ1 = calls;
    defer(callsʗ1[bump(ref x.n, 5)], ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint indexReceiver() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    var b = new slice<printer>(7){[6] = 66, [1] = 11};
    var bʗ1 = b;
    defer(ᴛ0 => ᴛ0.show(), bʗ1[bump(ref x.n, 5)], ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct table {
    internal nint n;
    internal cell c;
    internal array<Action<nint>> funcs = new(2);
    internal Actionꓸꓸꓸ<nint> many;
}

internal static nint up(this ref table t, nint n) {
    t.n += n;
    return t.n;
}

internal static Action<nint> see(nint n) {
    return [GoFunc("see.func1")] (nint a) => {
        fmt.Println("  see", n, a);
    };
}

internal static table newTable() {
    return new table(n: 1, funcs: array<Action<nint>>([see(10), see(11)]), many: [GoFunc("newTable.func1")] (params ꓸꓸꓸnint aʗp) => {
        var a = aʗp.slice();
        fmt.Println("  many", a);
    });
}

internal static partial nint calleeReads() { GoFrame ᒐ = default; try {
    var x = new cell(1);
    defer(see(x.n), bump(ref x.n, 5), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial /*[3]*/ array<nint> calleeReadsArray() { GoFrame ᒐ = default; try {
    var x = array<nint>([1, 2, 3]);
    defer(see(x[0]), bump(ref x[at(1)], 5), ref ᒐ);
    return x.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint calleeReadsMethod(table x) { GoFrame ᒐ = default; try {
    x = x.ΔClone();

    defer(see(x.n), x.up(5), ref ᒐ);
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial (nint, nint) calleeReadsElement() { GoFrame ᒐ = default; try {
    var x = new pair();
    defer(see(x.c.n), bump(ref x.k[at(1)], 5), ref ᒐ);
    defer(x.c.next(), ref ᒐ);
    return (x.k[1], x.c.n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint calleeOfTable() { GoFrame ᒐ = default; try {
    var x = newTable();
    var evalᴛ1 = at(1);
    defer(x.funcs[evalᴛ1], bump(ref x.n, 5), ref ᒐ);
    var evalᴛ2 = at(x.n);
    defer(x.funcs[evalᴛ2 - 6], x.up(5), ref ᒐ);
    x.funcs.Assign(new Action<nint>[]{}.array(2));
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint calleeField() { GoFrame ᒐ = default; try {
    var x = newTable();
    var evalᴛ1 = bump(ref x.n, 5);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), x.many, evalᴛ1, x.n, ref ᒐ);
    x.many = default;
    return x.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint goCalleeReads() {
    var x = new cell(1);
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ(sendTo(doneʗ1, x.n), bump(ref x.n, 5));
    return ᐸꟷ(done) * 10 + x.n;
}

internal static Action<nint> sendTo(channel<nint> done, nint n) {
    var doneʗ1 = done;
    return [GoFunc("sendTo.func1")] (nint a) => {
        doneʗ1.ᐸꟷ(n * 10 + a);
    };
}

partial struct store {
    internal Δsync.Mutex mu;
    internal nint count;
}

internal static Action @lock(this ж<store> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    s.count++;
    return Ꮡs.Ꮡmu.Unlock;
}

internal static Action guard(ж<Δsync.Mutex> mu) {
    mu.Lock();
    return mu.Unlock;
}

internal static Action trace(ж<store> Ꮡs, @string name) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.count += len(name);
    return [GoFunc("trace.func1")] () => {
        fmt.Println("  trace", name, Ꮡs.Value.count);
    };
}

internal static partial @string guardLocal() { GoFrame ᒐ = default; try {
    ref var s = ref heap(new store(), out var Ꮡs);
    defer(Ꮡs.@lock(), ref ᒐ);
    var evalᴛ1 = Ꮡs.Ꮡmu.TryLock();
    return fmt.Sprint(s.count, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial @string guardParameter(store pʗp) { GoFrame ᒐ = default; try {
    ref var p = ref heap(pʗp, out var Ꮡp);

    defer(Ꮡp.@lock(), ref ᒐ);
    var evalᴛ1 = Ꮡp.Ꮡmu.TryLock();
    return fmt.Sprint(p.count, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial store /*kept*/ guardResult() { heap<store>(out var Ꮡkept); GoFrame ᒐ = default; try {
    ref var kept = ref Ꮡkept.Value;

    defer(Ꮡkept.@lock(), ref ᒐ);
    var evalᴛ1 = Ꮡkept.Ꮡmu.TryLock();
    kept.count = kept.count * 10 + new map<bool, nint>{[true] = 1, [false] = 2}[evalᴛ1];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡkept.Value; }

internal static partial @string guardLoop() { GoFrame ᒐ = default; try {
    @string seen = "";
    for (nint i = 0; i < 3; i++) {
        ref var each = ref heap(new store(), out var Ꮡeach);
        each.count = i;
        defer(Ꮡeach.@lock(), ref ᒐ);
        defer(trace(Ꮡeach, "loop"), ref ᒐ);
        var evalᴛ1 = Ꮡeach.Ꮡmu.TryLock();
        seen += fmt.Sprint(each.count, evalᴛ1, " ");
    }
    return seen;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial @string guardField() { GoFrame ᒐ = default; try {
    ref var field = ref heap(new store(), out var Ꮡfield);
    defer(guard(Ꮡfield.Ꮡmu), ref ᒐ);
    return fmt.Sprint(Ꮡfield.Ꮡmu.TryLock());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial @string guardFree() {
    ref var free = ref heap(new store(), out var Ꮡfree);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("guardFree.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡfree.@lock(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var evalᴛ1 = Ꮡfree.Ꮡmu.TryLock();
    return fmt.Sprint(free.count, evalᴛ1);
}

internal static partial @string guardElement() { GoFrame ᒐ = default; try {
    ref var all = ref heap(new array<store>(2), out var Ꮡall);
    defer(Ꮡall.at<store>(at(1)).@lock(), ref ᒐ);
    var evalᴛ1 = Ꮡall.at<store>(1).Ꮡmu.TryLock();
    var evalᴛ2 = Ꮡall.at<store>(0).Ꮡmu.TryLock();
    return fmt.Sprint(all[1].count, evalᴛ1, evalᴛ2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static channel<nint> sent = new channel<nint>(0);

internal static void send(nint n) { sent.ᐸꟷ(n); }

internal static Action sender(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("sender.func1")] () => {
        sent.ᐸꟷ(n);
    };
}

internal static Func<nint, nint> senderInt(ref nint p) {
    p += 5;
    nint n = p;
    return [GoFunc("senderInt.func1")] (nint a) => {
        sent.ᐸꟷ(n + a);
        return a;
    };
}

internal static Action spawn⁔(/*this*/ ref cell c) {
    c.n += 4;
    nint n = c.n;
    return [GoFunc("(*cell).spawn.func1")] () => {
        sent.ᐸꟷ(n);
    };
}

internal static void send⁔(/*this*/ printer p) { sent.ᐸꟷ((nint)p); }

internal static partial nint goField() {
    var x = new cell(1);
    goǃ(send, bump(ref x.n, 7));
    var evalᴛ1 = ᐸꟷ(sent);
    return x.n * 100 + evalᴛ1;
}

internal static partial nint goNested(outer x) {
    x = x.ΔClone();

    goǃ(send, bump(ref x.c.n, 7) + bump(ref x.k[at(2)], 1));
    var evalᴛ1 = ᐸꟷ(sent);
    return x.c.n * 100 + evalᴛ1 + x.k[2];
}

internal static partial nint goElement() {
    var b = array<nint>([1, 2]);
    goǃ(send, bump(ref b[at(1)], 7));
    var evalᴛ1 = ᐸꟷ(sent);
    return b[1] * 100 + evalᴛ1;
}

internal static partial nint goPointer(ref cell p) {
    goǃ(send, bump(ref builtin.nonnil(ref p).n, 7));
    var evalᴛ1 = ᐸꟷ(sent);
    return p.n * 100 + evalᴛ1;
}

internal static partial nint goLiteral() {
    var x = new cell(1);
    goǃ([GoFunc("goLiteral.func1")] (nint n) => {
        sent.ᐸꟷ(n);
    }, bump(ref x.n, 7));
    var evalᴛ1 = ᐸꟷ(sent);
    return x.n * 100 + evalᴛ1;
}

internal static partial nint goFunction() {
    var x = new cell(1);
    goǃ(sender(ref x.n));
    var evalᴛ1 = ᐸꟷ(sent);
    return x.n * 100 + evalᴛ1;
}

internal static partial nint goArgument() {
    var x = new cell(1);
    goǃ((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), senderInt(ref x.n), bump(ref x.n, 2));
    var evalᴛ1 = ᐸꟷ(sent);
    return x.n * 100 + evalᴛ1;
}

internal static partial nint goMethod() {
    var x = new cell(1);
    goǃ(x.spawn());
    var evalᴛ1 = ᐸꟷ(sent);
    return x.n * 100 + evalᴛ1;
}

internal static partial nint goReceiver() {
    var x = new outer();
    goǃ(ᴛ0 => ᴛ0.send(), x.c.more());
    var evalᴛ1 = ᐸꟷ(sent);
    return x.c.n * 100 + evalᴛ1;
}

internal static void main() {
    fmt.Println("field", field());
    fmt.Println("nested", nested());
    fmt.Println("parameter", parameter(new cell(1)));
    fmt.Println("result", result());
    fmt.Println("receiver", new cell(1).receiver());
    fmt.Println("element", element());
    fmt.Println("elementField", elementField());
    var ᴛ2 = new cell(1);
    fmt.Println("pointer", pointer(ref ᴛ2));
    var ᴛ3 = new pair();
    fmt.Println("pointerElement", pointerElement(ref ᴛ3));
    var ᴛ4 = new nint[]{}.array(3);
    fmt.Println("pointerArray", pointerArray(ref ᴛ4));
    fmt.Println("pointerReceiver", (Ꮡ(new cell(1))).pointerReceiver());
    fmt.Println("localPointer", localPointer());
    fmt.Println("slice", Δslice());
    fmt.Println("ofGlobal", ofGlobal());
    fmt.Println("closureVariable", closureVariable());
    fmt.Println("insideClosure", insideClosure());
    fmt.Println("variable", variable());
    fmt.Println("wholeStruct", wholeStruct());
    fmt.Println("converted", converted());
    fmt.Println("generic", generic());
    fmt.Println("boxed", boxed());
    fmt.Println("loop", loop());
    fmt.Println("calleeForms", calleeForms((printer)3));

    var m = new map<nint, nint>{[8] = 1, [1] = 2};
    fmt.Println("builtins", builtins(m), m);
    fmt.Println("nilPointer", nilPointer(ref ((ж<cell>)default).DerefOrNull()));

    fmt.Println("function", function());
    fmt.Println("functionVariable", functionVariable());
    fmt.Println("functionElement", functionElement());
    fmt.Println("functionParameter", functionParameter(new cell(1)));
    fmt.Println("functionResult", functionResult());
    var ᴛ5 = new cell(1);
    fmt.Println("functionPointer", functionPointer(ref ᴛ5));
    fmt.Println("functionError", functionError());
    fmt.Println("functionArgument", functionArgument());
    fmt.Println("functionMany", functionMany());
    fmt.Println("functionKept", functionKept());
    fmt.Println("functionSlice", functionSlice());
    fmt.Println("valueReceiver", valueReceiver());
    fmt.Println("pointerResult", pointerResult());
    fmt.Println("interfaceResult", interfaceResult());
    fmt.Println("method", method());
    fmt.Println("methodOfField", methodOfField());
    fmt.Println("methodOfElement", methodOfElement());
    fmt.Println("methodReceiver", methodReceiver());
    fmt.Println("methodInterface", methodInterface());
    fmt.Println("index", index());
    fmt.Println("indexReceiver", indexReceiver());

    fmt.Println("calleeReads", calleeReads());
    fmt.Println("calleeReadsArray", calleeReadsArray());
    fmt.Println("calleeReadsMethod", calleeReadsMethod(new table(n: 1)));
    var (ᴛ6, ᴛ7) = calleeReadsElement();
    fmt.Println(ᴛ6, ᴛ7);
    fmt.Println("calleeOfTable", calleeOfTable());
    fmt.Println("calleeField", calleeField());

    ref var resultΔ1 = ref heap<store>(guardResult(), out var ᏑresultΔ1);
    fmt.Println("guardLocal", guardLocal());
    fmt.Println("guardParameter", guardParameter(new store(count: 4)));
    var evalᴛ1 = ᏑresultΔ1.Ꮡmu.TryLock();
    fmt.Println("guardResult", resultΔ1.count, evalᴛ1);
    fmt.Println("guardLoop", guardLoop());
    fmt.Println("guardField", guardField());
    fmt.Println("guardFree", guardFree());
    fmt.Println("guardElement", guardElement());

    fmt.Println("goField", goField());
    fmt.Println("goNested", goNested(new outer()));
    fmt.Println("goElement", goElement());
    var ᴛ8 = new cell(1);
    fmt.Println("goPointer", goPointer(ref ᴛ8));
    fmt.Println("goLiteral", goLiteral());
    fmt.Println("goFunction", goFunction());
    fmt.Println("goCalleeReads", goCalleeReads());
    fmt.Println("goArgument", goArgument());
    fmt.Println("goMethod", goMethod());
    fmt.Println("goReceiver", goReceiver());
}

} // end main_package
