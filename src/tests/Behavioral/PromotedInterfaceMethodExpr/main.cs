namespace go;

using fmt = fmt_package;
using sort = sort_package;
using lib = PromotedInterfaceMethodExpr.lib_package;
using PromotedInterfaceMethodExpr;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial interface namer {
    @string Name();
    @string Greet(@string to);
}

partial struct impl {
    internal @string n;
}

internal static @string Name(this impl i) { return i.n; }
internal static @string Greet(this impl i, @string to) { return i.n + " greets "u8 + to; }

partial struct S {
    /*embed*/ internal namer namer;
}

partial struct wrap {
    /*embed*/ internal namer namer;
}

partial struct D {
    /*embed*/ internal wrap wrap;
}
partial struct P {
    /*embed*/ internal ж<wrap> wrap;
}

partial struct Stringer {
    /*embed*/ public fmt_package.Stringer ΔStringer;
}

partial struct str /*@string*/;

internal static @string String(this str s) { return (@string)s; }

partial interface ops {
    nint Sum(nint @base, params ꓸꓸꓸnint xsʗp);
    (@string, nint) Split(@string s);
}

partial struct opsImpl {
}

internal static nint Sum(this opsImpl _, nint @base, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        @base += x;
    }
    return @base;
}

internal static (@string, nint) Split(this opsImpl _, @string s) { return (s[..1], len(s)); }

partial struct O {
    /*embed*/ internal ops ops;
}

partial struct byLen {
    /*embed*/ public sort_package.Interface Interface;
}

partial struct Q {
    /*embed*/ public ж<PromotedInterfaceMethodExpr.lib_package.Open> Open;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string renamedˢ = "renamed"u8;

internal static partial void local() {
    ref var s = ref heap<S>(new S(new impl("s")), out var Ꮡs);
    var byValue = ((Func<S, @string>)((p0) => p0.namer.Name()));
    var byPointer = ((Func<ж<S>, @string>)([GoWrapper("(*S).Name")] (p0) => builtin.wrapperRecv(p0).Value.namer.Name()));
    var greet = ((Func<S, @string, @string>)((p0, p1) => p0.namer.Greet(p1)));
    fmt.Println(byValue(s), byPointer(Ꮡs), greet(s, "go"), ((Func<ж<S>, @string, @string>)([GoWrapper("(*S).Greet")] (p0, p1) => builtin.wrapperRecv(p0).Value.namer.Greet(p1)))(Ꮡs, "ptr"));

    var s2 = s;
    s.namer = new impl("changed");
    fmt.Println(byValue(s2), byValue(s), byPointer(Ꮡs));

    ref var d = ref heap<D>(new D(new wrap(new impl("d"))), out var Ꮡd);
    ref var p = ref heap<P>(new P(Ꮡ(new wrap(new impl("p")))), out var Ꮡp);
    fmt.Println(((Func<D, @string>)((p0) => p0.wrap.namer.Name()))(d), ((Func<ж<D>, @string>)([GoWrapper("(*D).Name")] (p0) => builtin.wrapperRecv(p0).Value.wrap.namer.Name()))(Ꮡd), ((Func<P, @string>)((p0) => p0.wrap.Value.namer.Name()))(p), ((Func<ж<P>, @string>)([GoWrapper("(*P).Name")] (p0) => builtin.wrapperRecv(p0).Value.wrap.Value.namer.Name()))(Ꮡp), ((Func<P, @string, @string>)((p0, p1) => p0.wrap.Value.namer.Greet(p1)))(p, "embed"));

    fmt.Println(((Func<Stringer, @string>)((p0) => p0.ΔStringer.String()))(new Stringer((str)(@string)renamedˢ)));
}

internal static partial void crossPackage() {
    ref var h = ref heap<lib.Hidden>(out var Ꮡh);
    h = lib.NewHidden("hidden");
    ref var dp = ref heap<lib.Deep>(out var Ꮡdp);
    dp = lib.NewDeep("deep");
    ref var o = ref heap<lib.Open>(out var Ꮡo);
    o = lib.NewOpen("open");
    ref var sh = ref heap<lib.Shown>(out var Ꮡsh);
    sh = lib.NewShown("shown");
    fmt.Println(((Func<lib.Hidden, @string>)((p0) => p0.Name()))(h), ((Func<ж<lib.Hidden>, @string, @string>)([GoWrapper("(*Hidden).Greet", "PromotedInterfaceMethodExpr/lib")] (p0, p1) => builtin.wrapperRecv(p0).Value.Greet(p1)))(Ꮡh, "x"));
    fmt.Println(((Func<lib.Deep, @string>)((p0) => p0.Name()))(dp), ((Func<ж<lib.Deep>, @string>)([GoWrapper("(*Deep).Name", "PromotedInterfaceMethodExpr/lib")] (p0) => builtin.wrapperRecv(p0).Value.Name()))(Ꮡdp));
    fmt.Println(((Func<lib.Open, @string>)((p0) => p0.Name()))(o), ((Func<ж<lib.Open>, @string, @string>)([GoWrapper("(*Open).Greet", "PromotedInterfaceMethodExpr/lib")] (p0, p1) => builtin.wrapperRecv(p0).Value.Greet(p1)))(Ꮡo, "y"));
    fmt.Println(((Func<lib.Shown, @string>)((p0) => p0.Namer.Name()))(sh), ((Func<ж<lib.Shown>, @string>)([GoWrapper("(*Shown).Name", "PromotedInterfaceMethodExpr/lib")] (p0) => builtin.wrapperRecv(p0).Value.Namer.Name()))(Ꮡsh));
}

internal static partial void shapes() {
    ref var o = ref heap<O>(new O(new opsImpl()), out var Ꮡo);
    Funcꓸꓸꓸ<O, nint, nint, nint> sum = ((Funcꓸꓸꓸ<O, nint, nint, nint>)((p0, p1, p2) => p0.ops.Sum(p1, p2)));
    fmt.Println(sum(o, 1), sum(o, 1, 2, 3), ((Funcꓸꓸꓸ<ж<O>, nint, nint, nint>)([GoWrapper("(*O).Sum")] (p0, p1, p2) => builtin.wrapperRecv(p0).Value.ops.Sum(p1, p2)))(Ꮡo, 1, slice<nint>([4, 5]).ꓸꓸꓸ));
    var (head, n) = ((Func<O, @string, (@string, nint)>)((p0, p1) => p0.ops.Split(p1)))(o, "hello");
    var (ph, pn) = ((Func<ж<O>, @string, (@string, nint)>)([GoWrapper("(*O).Split")] (p0, p1) => builtin.wrapperRecv(p0).Value.ops.Split(p1)))(Ꮡo, "xy");
    fmt.Println(head, n, ph, pn);

    ref var l = ref heap<byLen>(new byLen(new sort.StringSlice(new @string[]{"b", "a", "c"}.slice())), out var Ꮡl);
    fmt.Println(((Func<byLen, nint>)((p0) => p0.Interface.Len()))(l), ((Func<byLen, nint, nint, bool>)((p0, p1, p2) => p0.Interface.Less(p1, p2)))(l, 0, 1), ((Func<ж<byLen>, nint, nint, bool>)([GoWrapper("(*byLen).Less")] (p0, p1, p2) => builtin.wrapperRecv(p0).Value.Interface.Less(p1, p2)))(Ꮡl, 1, 0));
    ((Action<ж<byLen>, nint, nint>)([GoWrapper("(*byLen).Swap")] (p0, p1, p2) => builtin.wrapperRecv(p0).Value.Interface.Swap(p1, p2)))(Ꮡl, 0, 1);
    ((Action<byLen, nint, nint>)((p0, p1, p2) => p0.Interface.Swap(p1, p2)))(l, 1, 2);
    fmt.Println(l.Interface);

    ref var op = ref heap<lib.Open>(lib.NewOpen("q"), out var Ꮡop);
    ref var q = ref heap<Q>(new Q(Ꮡop), out var Ꮡq);
    fmt.Println(((Func<Q, @string>)((p0) => p0.Open.Value.Name()))(q), ((Func<ж<Q>, @string, @string>)([GoWrapper("(*Q).Greet")] (p0, p1) => builtin.wrapperRecv(p0).Value.Open.Value.Greet(p1)))(Ꮡq, "z"));
}

internal static partial void nilPointerEmbed() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilPointerEmbed.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    Q q = new(nil);
    fmt.Println(((Func<Q, @string>)((p0) => p0.Open.Value.Name()))(q));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void nilInterface() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilInterface.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    S s = default;
    fmt.Println(((Func<S, @string>)((p0) => p0.namer.Name()))(s));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void nilPointer() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilPointer.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    ж<S> s = default;
    fmt.Println(((Func<ж<S>, @string>)([GoWrapper("(*S).Name")] (p0) => builtin.wrapperRecv(p0).Value.namer.Name()))(s));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    local();
    crossPackage();
    shapes();
    nilPointerEmbed();
    nilInterface();
    nilPointer();
}

} // end main_package
