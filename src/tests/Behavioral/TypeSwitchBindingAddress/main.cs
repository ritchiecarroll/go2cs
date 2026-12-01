namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct name {
    internal @string space;
    internal @string local;
}

partial struct start {
    internal name n;
    internal slice<name> attr;
}

partial struct end {
    internal name n;
}

partial struct resolver {
    internal map<@string, @string> ns;
}

internal static void fix(this ref resolver r, ж<name> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    var (v, ok) = r.ns[n.space, ꟷ]; if (ok) {
        n.space = v;
    }
}

internal static void reset(this ref resolver r, ж<end> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.n.space = "reset";
}

internal static any process(any tok, ж<resolver> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    switch (tok.type()) {
    case start t1ᴛ1: {
        ref var t1 = ref heap(t1ᴛ1, out var Ꮡt1);
        r.fix(Ꮡt1.Ꮡn);
        foreach (var i in range(len(t1.attr))) {
            r.fix(Ꮡ(t1.attr, i));
        }
        return t1;
    }
    case end t1ᴛ2: {
        ref var t1 = ref heap(t1ᴛ2, out var Ꮡt1);
        var p = Ꮡt1.Ꮡn;
        p.space = "held";
        r.reset(Ꮡt1);
        return t1;
    }}
    return tok;
}

partial struct NS /*[]nint*/;

public static void Push(this ref NS s, nint x) { s = append(s, x); }

partial struct box {
    internal nint n;
}

internal static void sliceArm(any x) {
    switch (x.type()) {
    case NS v: {
        [GoFunc("sliceArm.func1")] void show() {
            fmt.Println("slice closure", v);
        }
        var p = Ꮡ(v);
        p.ValueSlot = append(p.ValueSlot, (nint)7);
        var push = Ꮡ(v).Push;
        push(8);
        show();
        fmt.Println("slice body", v);
        break;
    }}
}

internal static void mapArm(any x) {
    switch (x.type()) {
    case map<@string, nint> v: {
        [GoFunc("mapArm.func1")] nint count() => len(v);
        var p = Ꮡ(v);
        p.ValueSlot = new map<@string, nint>{["a"] = 1, ["b"] = 2};
        fmt.Println("map", count(), len(v));
        break;
    }}
}

internal static void pointerArm(any x) {
    switch (x.type()) {
    case ж<box> v: {
        [GoFunc("pointerArm.func1")] nint get() => v.n;
        var p = Ꮡ(v);
        p.ValueSlot = Ꮡ(new box(9));
        fmt.Println("pointer", get(), v.n);
        break;
    }}
}

internal static void chanFuncIfaceArms(any x) {
    switch (x.type()) {
    case channel<nint> v: {
        var p = Ꮡ(v);
        p.ValueSlot = new channel<nint>(3);
        fmt.Println("chan", cap(v));
        break;
    }
    case {} Δv when Δv._ᶠ<Func<nint>>(out var v): {
        var p = Ꮡ(v);
        p.ValueSlot = [GoFunc("chanFuncIfaceArms.func1")] nint () => 42;
        fmt.Println("func", v());
        break;
    }
    case {} Δv when Δv._<fmt.Stringer>(out var v): {
        var p = Ꮡ(v);
        p.ValueSlot = default;
        fmt.Println("iface", v == nil);
        break;
    }}
}

internal static void typeParamArm<T>(any x, T next) {
    switch (x.type()) {
    case T v: {
        var p = Ꮡ(v);
        p.ValueSlot = next;
        fmt.Println("type param", (v).OrTypedNilOf());
        break;
    }}
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object multiChangedˢ = (@string)"multi changed"u8;

internal static void rebindArms(any x) {
    switch (x.type()) {
    case @string v: {
        fmt.Println("string", v);
        break;
    }
    case nint _:
    case int8 _: {
        var v = x;
        var p = Ꮡ(v);
        p.ValueSlot = multiChangedˢ;
        fmt.Println(v);
        break;
    }
    case null: {
        var v = x;
        var p = Ꮡ(v);
        p.ValueSlot = (nint)5;
        fmt.Println("nil arm", v);
        break;
    }
    default: {
        var v = x;
        var p = Ꮡ(v);
        p.ValueSlot = (nint)7;
        fmt.Println("default", v);
        break;
    }}
}

internal static void nearMisses(any x) {
    switch (x.type()) {
    case NS v: {
        var vʗ1 = v;
        [GoFunc("nearMisses.func1")] void show() {
            fmt.Println("near miss", len(vʗ1), vʗ1);
        }
        show();
        break;
    }
    case null: {
        var v = x;
        fmt.Println("nil read", v);
        break;
    }}
}

partial struct named /*num:nint*/;

internal static @string String(this named n) { return fmt.Sprint("named ", (nint)n); }

internal static void main() {
    sliceArm(new NS(new nint[]{1}.slice()));
    mapArm(new map<@string, nint>{});
    pointerArm(Ꮡ(new box(1)));
    chanFuncIfaceArms(new channel<nint>(0));
    chanFuncIfaceArms([GoFunc("main.func1")] nint () => 1);
    chanFuncIfaceArms((named)3);
    typeParamArm<nint>((nint)1, 2);
    rebindArms((nint)1);
    rebindArms(default);
    rebindArms(1.5D);
    nearMisses(new NS(new nint[]{4, 5}.slice()));
    nearMisses(default);

    var r = Ꮡ(new resolver(ns: new map<@string, @string>{["a"] = "urn:a"}));

    var s = process(new start(n: new name(space: "a", local: "x"), attr: [new(space: "a", local: "y")]), r)._<start>();
    fmt.Println(s.n.space, s.n.local);
    fmt.Println(s.attr[0].space, s.attr[0].local);

    var e = process(new end(n: new name(space: "z", local: "w")), r)._<end>();
    fmt.Println(e.n.space, e.n.local);
}

} // end main_package
