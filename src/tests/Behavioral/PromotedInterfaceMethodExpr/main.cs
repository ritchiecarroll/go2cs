namespace go;

using fmt = fmt_package;
using lib = PromotedInterfaceMethodExpr.lib_package;
using PromotedInterfaceMethodExpr;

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

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string renamedˢ = "renamed"u8;

internal static void local() {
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

internal static void crossPackage() {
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

internal static void nilInterface() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilInterface.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    S s = default;
    fmt.Println(((Func<S, @string>)((p0) => p0.namer.Name()))(s));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilPointer() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilPointer.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    ж<S> s = default;
    fmt.Println(((Func<ж<S>, @string>)([GoWrapper("(*S).Name")] (p0) => builtin.wrapperRecv(p0).Value.namer.Name()))(s));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    local();
    crossPackage();
    nilInterface();
    nilPointer();
}

} // end main_package
