namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸжnode = variadic<ж<main_package.node>>;

partial class main_package {

partial struct inner {
    internal nint v;
    internal slice<nint> s;
}

internal static void bump(this ref inner i) { i.v++; }

public partial struct node {
    internal nint v;
    internal nint w;
    internal slice<nint> s;
    internal ж<node> next;
    internal inner @in;
    internal array<nint> a = new(3);
    internal map<@string, nint> m;
    internal @string name;
    internal any any;
}

partial struct PT /*ж<node>*/;

partial struct holder {
    internal ж<node> p;
}

internal static nint steps;
internal static ж<node> gnil;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    steps = 0;
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, "steps", steps, "recovered:", recover());
    }, ref ᒐ);
    f();
    fmt.Println(name, "went on");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void star⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n);
    steps++;
}

internal static void field⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).v;
    steps++;
}

internal static void nested⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).@in.v;
    steps++;
}

internal static void Δslice⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).@in.s;
    steps++;
}

internal static void pointer⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).next;
    steps++;
}

internal static void whole⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).@in;
    steps++;
}

internal static void Δarray⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).a;
    steps++;
}

internal static void element⁔(/*this*/ ref node n) {
    _ = n.a[1];
    steps++;
}

internal static void sum⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).v + n.w;
    steps++;
}

internal static void compare⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).v == 3;
    steps++;
}

internal static void negate⁔(/*this*/ ref node n) {
    _ = -builtin.nonnil(ref n).v;
    steps++;
}

internal static void paren⁔(/*this*/ ref node n) {
    _ = (builtin.nonnil(ref n)).v;
    steps++;
}

internal static void convert⁔(/*this*/ ref node n) {
    _ = (int64)builtin.nonnil(ref n).v;
    steps++;
}

internal static void str⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).name;
    steps++;
}

internal static void toAny⁔(/*this*/ ref node n) {
    _ = (any)builtin.nonnil(ref n).v;
    steps++;
}

internal static void length⁔(/*this*/ ref node n) {
    _ = len(n.s);
    steps++;
}

internal static void arrayLength⁔(/*this*/ ref node n) {
    _ = /* len(n.a) */ (nint)3;
    steps++;
}

internal static void guarded⁔(/*this*/ ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    _ = Ꮡn != nil && builtin.nonnil(ref n).v > 0;
    steps++;
}

internal static void local⁔(/*this*/ ref node n) {
    nint x = builtin.nonnil(ref n).v;
    _ = x;
    steps++;
}

internal static void localStar⁔(/*this*/ ref node n) {
    var x = builtin.nonnil(ref n).ΔClone();
    _ = x;
    steps++;
}

internal static void localVar⁔(/*this*/ ref node n) {
    nint x = builtin.nonnil(ref n).v;
    _ = x;
    steps++;
}

internal static void localTyped⁔(/*this*/ ref node n) {
    nint x = builtin.nonnil(ref n).v;
    _ = x;
    steps++;
}

internal static void localLater⁔(/*this*/ ref node n) {
    nint x = default;
    x = builtin.nonnil(ref n).v;
    _ = x;
    steps++;
}

internal static void blankVar⁔(/*this*/ ref node n) {
    nint _ᴛ1 = builtin.nonnil(ref n).v;
    steps++;
}

internal static void blankVar2⁔(/*this*/ ref node n) {
    nint _ᴛ1 = builtin.nonnil(ref n).v, _ᴛ2 = builtin.nonnil(ref n).w;
    steps++;
}

internal static void tuple⁔(/*this*/ ref node n) {
    _ = steps;
    _ = builtin.nonnil(ref n).v;
    steps++;
}

internal static void tupleMixed⁔(/*this*/ ref node n) {
    nint x = 0;
    (_, x) = (builtin.nonnil(ref n).v, 1);
    steps += x;
}

internal static void tupleDefine⁔(/*this*/ ref node n) {
    _ = builtin.nonnil(ref n).v;
    nint x = 1;
    steps += x;
}

internal static void used⁔(/*this*/ ref node n) {
    nint x = n.v;
    steps++;
    fmt.Println(x);
}

internal static void inIf⁔(/*this*/ ref node n) {
    if (builtin.nonnil(ref n).v > 0) {
    }
    steps++;
}
internal static void inIfInit⁔(/*this*/ ref node n) {
    nint x = builtin.nonnil(ref n).v; if (true) {
        _ = x;
        steps++;
    }
}
internal static void inSwitch⁔(/*this*/ ref node n) {
    switch (builtin.nonnil(ref n).v) {
}

    steps++;
}
internal static void inSwitchDefault⁔(/*this*/ ref node n) {
    switch (builtin.nonnil(ref n).v) {
    default: {
        steps++;
        break;
    }}

}
internal static void inSwitchCases⁔(/*this*/ ref node n) {
    switch (builtin.nonnil(ref n).v) {
    case 1: {
        break;
    }
    case 2: {
        break;
    }}

    steps++;
}
internal static void inFor⁔(/*this*/ ref node n) {
    for (nint i = n.v; i < 0; i++) {
    }
    steps++;
}

internal static void closure⁔(/*this*/ ж<node> Ꮡn) {
    func([GoFunc("(*node).closure.func1")] () => {
        _ = Ꮡn.Value.v;
        steps++;
    })();
    steps++;
}

internal static partial void closureStar⁔(/*this*/ ж<node> Ꮡn) {
    [GoFunc("(*node).closureStar.func1")] void f() {
        _ = Ꮡn.Value;
        steps++;
    }
    f();
}

internal static void deferred⁔(/*this*/ ж<node> Ꮡn) { GoFrame ᒐ = default; try {
    ref var n = ref Ꮡn.DerefOrNull();

    defer([GoFunc("(*node).deferred.func1")] () => {
        steps += 10;
    }, ref ᒐ);
    _ = builtin.nonnil(ref n).v;
    steps++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<node> stored⁔(/*this*/ ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    _ = builtin.nonnil(ref n).v;
    steps++;
    return Ꮡn;
}

internal static void set⁔(/*this*/ ref node n, nint v) {
    _ = builtin.nonnil(ref n);
    steps++;
    n.v = v;
}

internal static void repoint⁔(/*this*/ ж<node> Ꮡn, ж<node> o) {
    ref var n = ref Ꮡn.DerefOrNull();

    Ꮡn = o; n = ref Ꮡn.DerefOrNull();
    _ = builtin.nonnil(ref n).v;
    steps++;
}

internal static void order⁔(/*this*/ ref node n) {
    steps++;
    _ = builtin.nonnil(ref n).v;
    steps++;
}

internal static void param(ref node p) {
    _ = builtin.nonnil(ref p).v;
    steps++;
}

internal static void paramStar(ref node p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramTwo(ref node p, ref node q) {
    _ = builtin.nonnil(ref p).v + builtin.nonnil(ref q).v;
    steps++;
}

internal static void paramInt(ref nint p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramSlice(ref slice<nint> p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramString(ref @string p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramPointer(ref ж<node> p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramPointer2(ref ж<node> p) {
    _ = builtin.nonnil(ref p).Value;
    steps++;
}

internal static void paramFunc(ref Action p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramAny(ref any p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramError(ref error p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramMap(ref map<nint, nint> p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramChan(ref channel<nint> p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramArray(ref array<nint> p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramNamed(PT p) {
    _ = p.v;
    steps++;
}

internal static void paramNamedStar(PT p) {
    _ = p.Value;
    steps++;
}

internal static void paramKeyword(ref node @ref) {
    _ = builtin.nonnil(ref @ref).v;
    steps++;
}

internal static void paramShadow(ref node p) {
    _ = builtin.nonnil(ref p).v;
    {
        var pΔ1 = Ꮡ(new node(v: 3));
        _ = pΔ1.v;
        steps++;
    }
}

internal static void paramGeneric<T>(ref T p) {
    _ = builtin.nonnil(ref p);
    steps++;
}

internal static void paramPointerCore(ж<node> Ꮡp)
    /* where P : *node (erased: P renders as ж<node>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    _ = (builtin.nonnil(ref p)).v;
    steps++;
}

internal static void variadic(params ꓸꓸꓸжnode psʗp) {
    var ps = psʗp.sslice();

    _ = ps[0].v;
    steps++;
}

internal static ж<node> /*p*/ result() {
    ж<node> p = default;

    _ = p.v;
    steps++;
    return p;
}

internal static void use(params ꓸꓸꓸany ʗp) { }

internal static partial void addresses(ж<node> p) {
    @try("address", [GoFunc("addresses.func1")] () => {
        var x = p.Ꮡw;
        _ = x;
        steps++;
    });
}

internal static void addrField(ж<node> p) {
    var x = p.Ꮡw;
    _ = x;
    steps++;
}

internal static void addrBlank(ж<node> p) {
    _ = p.Ꮡw;
    steps++;
}

internal static void addrNested(ж<node> p) {
    var x = p.Ꮡin.Ꮡv;
    _ = x;
    steps++;
}

internal static void addrInner(ж<node> p) {
    var x = p.Ꮡin;
    _ = x;
    steps++;
}

internal static void addrArray(ж<node> p) {
    var x = p.Ꮡa;
    _ = x;
    steps++;
}

internal static void addrElement(ж<node> p) {
    var x = p.at(node.Ꮡa, 1);
    _ = x;
    steps++;
}

internal static void addrMethod(ж<node> p) {
    var f = p.Ꮡin.bump;
    _ = f;
    steps++;
}

internal static void addrPassed(ж<node> p) {
    use(p.Ꮡw);
    steps++;
}

internal static ж<nint> addrReturned(ж<node> p) { return p.Ꮡw; }

internal static void addrGeneric(ж<node> p)
    /* where P : *node (erased: P renders as ж<node>) */
{
    var x = p.Ꮡw;
    _ = x;
    steps++;
}

internal static void addrReceiver⁔(/*this*/ ж<node> Ꮡn) {
    var x = Ꮡn.Ꮡw;
    _ = x;
    steps++;
}

internal partial struct main_methods /*dyn*/ {
    internal @string name;
    internal Action<ж<node>> f;
}

internal static void main() {
    var methods = slice<main_methods>([
        new("star", ((Action<ж<node>>)(mainᴛnode.star))), new("field", ((Action<ж<node>>)(mainᴛnode.field))), new("nested", ((Action<ж<node>>)(mainᴛnode.nested))), new("slice", ((Action<ж<node>>)(mainᴛnode.Δslice))),
        new("pointer", ((Action<ж<node>>)(mainᴛnode.pointer))), new("whole", ((Action<ж<node>>)(mainᴛnode.whole))), new("array", ((Action<ж<node>>)(mainᴛnode.Δarray))), new("element", ((Action<ж<node>>)(mainᴛnode.element))),
        new("sum", ((Action<ж<node>>)(mainᴛnode.sum))), new("compare", ((Action<ж<node>>)(mainᴛnode.compare))), new("negate", ((Action<ж<node>>)(mainᴛnode.negate))), new("paren", ((Action<ж<node>>)(mainᴛnode.paren))),
        new("convert", ((Action<ж<node>>)(mainᴛnode.convert))), new("str", ((Action<ж<node>>)(mainᴛnode.str))), new("toAny", ((Action<ж<node>>)(mainᴛnode.toAny))), new("length", ((Action<ж<node>>)(mainᴛnode.length))),
        new("arrayLength", ((Action<ж<node>>)(mainᴛnode.arrayLength))), new("guarded", ((Action<ж<node>>)(main_package.guarded⁔))), new("local", ((Action<ж<node>>)(mainᴛnode.local))),
        new("localStar", ((Action<ж<node>>)(mainᴛnode.localStar))), new("localVar", ((Action<ж<node>>)(mainᴛnode.localVar))), new("localTyped", ((Action<ж<node>>)(mainᴛnode.localTyped))),
        new("localLater", ((Action<ж<node>>)(mainᴛnode.localLater))), new("blankVar", ((Action<ж<node>>)(mainᴛnode.blankVar))), new("blankVar2", ((Action<ж<node>>)(mainᴛnode.blankVar2))),
        new("tuple", ((Action<ж<node>>)(mainᴛnode.tuple))), new("tupleMixed", ((Action<ж<node>>)(mainᴛnode.tupleMixed))), new("tupleDefine", ((Action<ж<node>>)(mainᴛnode.tupleDefine))),
        new("used", ((Action<ж<node>>)(mainᴛnode.used))), new("inIf", ((Action<ж<node>>)(mainᴛnode.inIf))), new("inIfInit", ((Action<ж<node>>)(mainᴛnode.inIfInit))), new("inSwitch", ((Action<ж<node>>)(mainᴛnode.inSwitch))),
        new("inSwitchDefault", ((Action<ж<node>>)(mainᴛnode.inSwitchDefault))), new("inSwitchCases", ((Action<ж<node>>)(mainᴛnode.inSwitchCases))),
        new("inFor", ((Action<ж<node>>)(mainᴛnode.inFor))), new("closure", ((Action<ж<node>>)(main_package.closure⁔))), new("closureStar", ((Action<ж<node>>)(main_package.closureStar⁔))),
        new("deferred", ((Action<ж<node>>)(main_package.deferred⁔))), new("order", ((Action<ж<node>>)(mainᴛnode.order))), new("addrReceiver", ((Action<ж<node>>)(main_package.addrReceiver⁔)))
    ]);
    foreach (var (_, vᴛ1) in range(methods)) {
        ref var m = ref heap(new main_methods(), out var Ꮡm);
        m = vᴛ1;

        var mʗ1 = m;
        @try(m.name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
            mʗ1.f(nil);
        });
        var mʗ2 = m;
        @try(m.name + " ok"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
            mʗ2.f(Ꮡ(new node(v: 1, w: 2)));
        });
    }
    @try("direct star", [GoFunc("main.func3")] () => {
        gnil.star();
    });
    @try("direct field", [GoFunc("main.func4")] () => {
        gnil.field();
    });
    @try("direct local", [GoFunc("main.func5")] () => {
        ж<node> n = default;
        n.localStar();
    });
    @try("stored", [GoFunc("main.func6")] () => {
        gnil.stored();
    });
    @try("set", [GoFunc("main.func7")] () => {
        gnil.set(3);
    });
    @try("repoint", [GoFunc("main.func8")] () => {
        gnil.repoint(Ꮡ(new node()));
    });
    @try("repoint nil", [GoFunc("main.func9")] () => {
        (Ꮡ(new node())).repoint(nil);
    });

    @try("param", [GoFunc("main.func10")] () => {
        param(ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramStar", [GoFunc("main.func11")] () => {
        paramStar(ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramTwo", [GoFunc("main.func12")] () => {
        var ᴛ1 = new node();
        paramTwo(ref ᴛ1, ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramInt", [GoFunc("main.func13")] () => {
        paramInt(ref ((ж<nint>)default).DerefOrNull());
    });
    @try("paramSlice", [GoFunc("main.func14")] () => {
        paramSlice(ref ((ж<slice<nint>>)default).DerefOrNull());
    });
    @try("paramString", [GoFunc("main.func15")] () => {
        paramString(ref ((ж<@string>)default).DerefOrNull());
    });
    @try("paramPointer", [GoFunc("main.func16")] () => {
        paramPointer(ref ((ж<ж<node>>)default).DerefOrNull());
    });
    @try("paramPointer2", [GoFunc("main.func17")] () => {
        paramPointer2(ref ((ж<ж<node>>)default).DerefOrNull());
    });
    @try("paramPointer2 held", [GoFunc("main.func18")] () => {
        ref var p = ref heap<ж<node>>(out var Ꮡp);
        paramPointer2(ref (Ꮡp).DerefOrNull());
    });
    @try("paramFunc", [GoFunc("main.func19")] () => {
        paramFunc(ref ((ж<Action>)default).DerefOrNull());
    });
    @try("paramAny", [GoFunc("main.func20")] () => {
        paramAny(ref ((ж<any>)default).DerefOrNull());
    });
    @try("paramError", [GoFunc("main.func21")] () => {
        paramError(ref ((ж<error>)default).DerefOrNull());
    });
    @try("paramMap", [GoFunc("main.func22")] () => {
        paramMap(ref ((ж<map<nint, nint>>)default).DerefOrNull());
    });
    @try("paramChan", [GoFunc("main.func23")] () => {
        paramChan(ref ((ж<channel<nint>>)default).DerefOrNull());
    });
    @try("paramArray", [GoFunc("main.func24")] () => {
        paramArray(ref ((ж<array<nint>>)default).DerefOrNull());
    });
    @try("paramNamed", [GoFunc("main.func25")] () => {
        paramNamed(nil);
    });
    @try("paramNamedStar", [GoFunc("main.func26")] () => {
        paramNamedStar(nil);
    });
    @try("paramKeyword", [GoFunc("main.func27")] () => {
        paramKeyword(ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramShadow", [GoFunc("main.func28")] () => {
        paramShadow(ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramShadow ok", [GoFunc("main.func29")] () => {
        var ᴛ2 = new node();
        paramShadow(ref ᴛ2);
    });
    @try("paramGeneric", [GoFunc("main.func30")] () => {
        paramGeneric<nint>(ref ((ж<nint>)default).DerefOrNull());
    });
    @try("paramGeneric node", [GoFunc("main.func31")] () => {
        paramGeneric<node>(ref ((ж<node>)default).DerefOrNull());
    });
    @try("paramPointerCore", [GoFunc("main.func32")] () => {
        paramPointerCore(nil);
    });
    @try("variadic", [GoFunc("main.func33")] () => {
        variadic((ж<node>)(nil), (ж<node>)(nil));
    });
    @try("result", [GoFunc("main.func34")] () => {
        result();
    });
    @try("literal", [GoFunc("main.func35")] () => {
        func([GoFunc("main.func35.1")] (ж<node> p) => {
            _ = p.v;
            steps++;
        })(nil);
    });
    @try("literalStar", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func36")] () => {
        [GoFunc("main.func36.1")] void f(ж<node> p) {
            _ = p.Value;
            steps++;
        }
        f(nil);
    });
    @try("global", [GoFunc("main.func37")] () => {
        _ = gnil.v;
        steps++;
    });
    @try("globalStar", [GoFunc("main.func38")] () => {
        _ = gnil.Value;
        steps++;
    });
    @try("held zero", [GoFunc("main.func39")] () => {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = 0;
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        s = slice<nint>(default);
        ref var a = ref heap<any>(out var Ꮡa);
        a = (any)default;
        paramInt(ref (Ꮡi).DerefOrNull());
        paramSlice(ref (Ꮡs).DerefOrNull());
        paramAny(ref (Ꮡa).DerefOrNull());
    });

    ref var h = ref heap<holder>(out var Ꮡh);
    h = new holder(p: nil);
    var r = (PT)nil;
    ж<node> z = default;

    foreach (var (_, vᴛ2) in range(new main_methods[]{
        new("addrField", addrField), new("addrBlank", addrBlank), new("addrNested", addrNested), new("addrInner", addrInner),
        new("addrArray", addrArray), new("addrElement", addrElement), new("addrMethod", addrMethod), new("addrPassed", addrPassed),
        new("addrReturned", [GoFunc("main.func40")] (ж<node> p) => {
            addrReturned(p);
            steps++;
        }), new("addrGeneric", [GoFunc("main.func41")] (ж<node> p) => {
        addrGeneric(p);
    })
    }.slice())) {
        ref var a = ref heap(new main_methods(), out var Ꮡa);
        a = vᴛ2;

        var aʗ1 = a;
        @try(a.name + " word"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func42")] () => {
            aʗ1.f(nil);
        });
        var aʗ2 = a;
        @try(a.name + " conversion"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func43")] () => {
            aʗ2.f((ж<node>)nil);
        });
        var aʗ3 = a;
        var hʗ1 = h;
        @try(a.name + " field"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func44")] () => {
            aʗ3.f(hʗ1.p);
        });
        var aʗ4 = a;
        var rʗ1 = r;
        @try(a.name + " named"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func45")] () => {
            aʗ4.f(rʗ1);
        });
        var aʗ5 = a;
        var zʗ1 = z;
        @try(a.name + " zero"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func46")] () => {
            aʗ5.f(zʗ1);
        });
        var aʗ6 = a;
        @try(a.name + " ok"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func47")] () => {
            aʗ6.f(Ꮡ(new node()));
        });
    }
    @try("address local word", [GoFunc("main.func48")] () => {
        var p = (ж<node>)nil;
        var x = p.Ꮡw;
        _ = x;
        steps++;
    });
    addresses(nil);
    var hʗ2 = h;
    @try("address of holder", [GoFunc("main.func49")] () => {
        var x = hʗ2.p.Ꮡw;
        _ = x;
        steps++;
    });
    @try("address in literal", [GoFunc("main.func50")] () => {
        var x = new holder().p.Ꮡw;
        _ = x;
        steps++;
    });
    methodValues();
    literals();
    hot();
}

} // end main_package
