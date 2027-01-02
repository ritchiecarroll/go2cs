namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸoption = variadic<main_package.option>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static void store(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, (nint)9);
    fmt.Println("store", vals, len(vals), p == Ꮡvals);
}

partial struct option {
    internal @string name;
    internal nint level;
}

internal static void withDefaults(ref slice<option> opts) {
    if (len(opts) == 0) {
        opts = append(opts, new option("default", 1));
    }
    opts = append(opts, new option("last", 2));
}

internal static void construct(@string name, params ꓸꓸꓸoption optsʗp) {
    var opts = optsʗp.slice();

    withDefaults(ref opts);
    fmt.Println("construct", name, opts);
}

internal static nint count(ref slice<nint> xs) { return len(xs); }

internal static void onlyRead(params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.slice();

    fmt.Println("only read", count(ref vals), vals);
}

partial struct holder {
    internal ж<slice<@string>> list;
}

internal static void add(this holder h, @string s) { h.list.ValueSlot = append(h.list.ValueSlot, s); }

internal static void inStruct(params ꓸꓸꓸstring namesʗp) {
    ref var names = ref heap(namesʗp.slice(), out var Ꮡnames);

    var h = new holder(Ꮡnames);
    h.add("x");
    names = append(names, (@string)"y");
    fmt.Println("in a struct", names, h.list.ValueSlot);
}

internal static (ж<slice<nint>>, Func<slice<nint>>) returned(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    return (Ꮡvals, [GoFunc("returned.func1")] () => Ꮡvals.ValueSlot);
}

internal static partial void inClosure(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    [GoFunc("inClosure.func1")] void add(nint n) {
        var p = Ꮡvals;
        p.ValueSlot = append(p.ValueSlot, n);
    }
    add(7);
    fmt.Println("in a closure", vals);
    vals = vals[1..];
    add(8);
    fmt.Println("in a closure", vals);
}

internal static partial void redefined(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    [GoFunc("redefined.func1")] void add(nint n) {
        var p = Ꮡvals;
        p.ValueSlot = append(p.ValueSlot, n);
    }
    add(7);
    (vals, nint size) = (vals[1..], len(vals));
    add(8);
    fmt.Println("redefined", vals, size);
}

internal static partial void inGoroutine(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([GoFunc("inGoroutine.func1")] (ж<slice<nint>> p) => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        p.ValueSlot = append(p.ValueSlot, (nint)1);
        Ꮡvals.ValueSlot = append(Ꮡvals.ValueSlot, (nint)2);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, Ꮡvals);
    Ꮡwg.Wait();
    fmt.Println("in a goroutine", vals);
}

internal static void inDefer(params ꓸꓸꓸnint valsʗp) { GoFrame ᒐ = default; try {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    defer([GoFunc("inDefer.func1")] () => {
        fmt.Println("in a defer", Ꮡvals.ValueSlot);
    }, ref ᒐ);
    defer(ᴛ1 => push(ref ᴛ1.DerefOrNull(), 5), Ꮡvals, ref ᒐ);
    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, (nint)4);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void push(ref slice<nint> p, nint n) { p = append(p, n); }

partial struct server {
    internal slice<option> opts;
}

internal static ж<server> configure(this ж<server> Ꮡs, params ꓸꓸꓸoption optsʗp) {
    var opts = optsʗp.slice();
    ref var s = ref Ꮡs.DerefOrNull();

    withDefaults(ref opts);
    s.opts = opts;
    return Ꮡs;
}

internal static slice<@string> names(this server s, params ꓸꓸꓸstring extraʗp) {
    ref var extra = ref heap(extraʗp.slice(), out var Ꮡextra);

    var p = Ꮡextra;
    foreach (var (_, o) in range(s.opts)) {
        p.ValueSlot = append(p.ValueSlot, o.name);
    }
    return extra;
}

internal static slice<T> grow<T>(T v, params variadic<T> valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, v.ΔCopy());
    return vals;
}

partial struct stack<T> {
    internal slice<T> all;
}

internal static nint push⁔<T>(/*this*/ ref stack<T> s, params variadic<T> valsʗp) {
    var vals = valsʗp.slice();

    reverse(ref vals);
    s.all = appendꓸꓸꓸ(s.all, vals);
    return len(vals);
}

internal static void reverse<T>(ref slice<T> p) {
    slice<T> @out = default;
    for (nint i = len(p) - 1; i >= 0; i--) {
        @out = append(@out, (p)[i].ΔCopy());
    }
    p = @out;
}

[GoLazy] partial class lazyᴛatPackageLevel { internal static Funcꓸꓸꓸ<nint, slice<nint>> atPackageLevel = [GoFunc("init.func1")] (params ꓸꓸꓸnint valsʗp) => {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);
    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, (nint)3);
    return vals;
}; }

internal static partial void literals(params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.slice();

    [GoFunc("literals.func1")] void inner(params ꓸꓸꓸnint valsΔ1ʗp) {
        ref var valsΔ1 = ref heap(valsΔ1ʗp.slice(), out var ᏑvalsΔ1);
        var p = ᏑvalsΔ1;
        p.ValueSlot = append(p.ValueSlot, (nint)6);
        fmt.Println("literal", valsΔ1);
    }
    inner(vals.ꓸꓸꓸ);
    inner();
    ((Actionꓸꓸꓸ<@string>)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("literals.func2")] (params ꓸꓸꓸstring @paramsʗp) => {
        ref var @params = ref heap(@paramsʗp.slice(), out var Ꮡparams);
        [GoFunc("literals.func2.1")] void push(@string s) {
            var p = Ꮡparams;
            p.ValueSlot = append(p.ValueSlot, s);
        }
        push("b");
        (@params, nint n) = (append(@params, (@string)"c"), len(@params));
        fmt.Println("called in place", @params, n);
    }))("a");
    nint size = ((Funcꓸꓸꓸ<nint, nint>)([GoFunc("literals.func3")] (params ꓸꓸꓸnint valsΔ2ʗp) => {
        ref var valsΔ2 = ref heap(valsΔ2ʗp.slice(), out var ᏑvalsΔ2);
        var p = ᏑvalsΔ2;
        p.ValueSlot = (p.ValueSlot)[..1];
        return len(valsΔ2);
    }))(4, 5, 6);
    fmt.Println("with a result", size, vals);
}

internal static void elements(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    vals[0] = 1;
    var p = Ꮡvals;
    (p.ValueSlot)[1] = 2;
    var e = Ꮡ(vals, 2);
    e.Value = 3;
    p.ValueSlot = append(p.ValueSlot, (nint)4);
    (p.ValueSlot)[0]++;
    fmt.Println("elements", vals, cap(vals) >= 4);
}

internal static void forward(params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.slice();

    push(ref vals, 10);
    elements(vals.ꓸꓸꓸ);
    fmt.Println("forward", vals);
}

internal static void kinds(params ꓸꓸꓸany valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, (any)(len(p.ValueSlot)), (any)(p == Ꮡvals));
    foreach (var (i, v) in range(vals)) {
        fmt.Print(i, "=", v, " ");
    }
    fmt.Println();
}

internal static void rows(nint @string, params variadic<array<nint>> rowsʗp) {
    ref var rows = ref heap(rowsʗp.slice(), out var Ꮡrows);

    var q = Ꮡrows;
    (q.ValueSlot)[0][1] = @string;
    q.ValueSlot = append(q.ValueSlot, array<nint>([@string, @string]));
    fmt.Println("rows", rows.OrTypedNil(2L));
}

partial struct list /*[]nint*/;

internal static void add(this ref list l, nint n) { l = append(l, n); }

internal static void converted(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    var l = Ꮡvals.Reinterpret<slice<nint>, list>();
    l.add(5);
    fmt.Println("converted", vals);
}

internal static partial void main() {
    store(4);
    store();
    construct("empty");
    construct("one", new option("o", 5));
    onlyRead(1, 2, 3);
    inStruct("a", "b");
    var (p, read) = returned(1);
    p.ValueSlot = append(p.ValueSlot, (nint)2);
    fmt.Println("returned", read());
    inClosure(1, 2);
    redefined(1, 2);
    inGoroutine(0);
    inDefer(3);
    var s = @new<server>().configure(new option("s", 0));
    var evalᴛ1 = s.names("first");
    fmt.Println("method", s.opts, evalᴛ1);
    fmt.Println("generic", grow((@string)"z", (@string)"a", (@string)"b"), grow(1.5D), grow<error>(default));
    stack<rune> st = default;
    fmt.Println("generic method", st.push((rune)'a', (rune)'b', (rune)'c'), (@string)st.all);
    fmt.Println("package level", atPackageLevel(1, 2));
    literals(1);
    var shared = new slice<nint>(3, 5);
    elements(shared.ꓸꓸꓸ);
    fmt.Println("caller", shared, shared[..4]);
    elements(7, 7, 7);
    forward(shared.slice(0, 3, 3).ꓸꓸꓸ);
    fmt.Println("caller", shared);
    store(shared[..1].ꓸꓸꓸ);
    fmt.Println("caller", shared);
    kinds("a", (nint)2, (any)(default));
    var grid = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1])}.slice(), 2);
    rows(8, grid.ꓸꓸꓸ);
    rows(9, grid[0].Clone());
    fmt.Println("caller", grid.OrTypedNil(2L));
    converted(1);
    elementFields();
}

} // end main_package
