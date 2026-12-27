namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using lib = ConstraintStructEmbeddedInterface.lib_package;
using Δio = io_package;
using strings = strings_package;
using ConstraintStructEmbeddedInterface;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static @string /*s*/ names<T>(params variadic<T> xsʗp)
    where T : lib.Namer
{
    @string s = default;
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        s += x.Name() + ";"u8;
    }
    return s;
}

internal static void logs<T>(slice<T> xs)
    where T : lib.Logger
{
    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        ref var into = ref heap<slice<nint>>(out var Ꮡinto);
        var (n, err) = x.Move(i, 5, Ꮡinto);
        fmt.Println(x.Name(), x.Logf("(%d,%v)", i, "z"), n, err, into);
        x.Reset();
        fmt.Println(x.Name());
    }
}

internal static slice<A> /*r*/ keys<A, T>(slice<T> xs, A a)
    where T : lib.Pair<A>
{
    slice<A> r = default;
    a = a.ΔCopy();

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        r = append(r, x.Put(a), x.Key());
    }
    return r;
}

internal static @string /*s*/ drain<T>(slice<T> xs)
    where T : Δio.Reader
{
    @string s = default;

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        var b = new slice<byte>(4);
        var (n, err) = x.Read(b);
        s += fmt.Sprint((@string)(b.slice(0, n)), err, ";");
    }
    return s;
}

partial struct kv {
    internal nint k;
}

internal static nint Key(this ref kv p) { return p.k; }

internal static nint Put(this ref kv p, nint n) {
    nint o = p.k;
    p.k = n;
    return o;
}

partial struct a1 {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logger Logger;
}
partial struct a2 {
    /*embed*/ internal a1 a1;
    internal nint x;
}
partial struct a3 {
    /*embed*/ internal ж<a2> a2;
    internal @string y;
}
partial struct a4 {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logged Logged;
}
partial struct a5 {
    /*embed*/ public ж<ConstraintStructEmbeddedInterface.lib_package.Logged> Logged;
}
partial struct a6 {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Hid Hid;
}

// Go method set entry for the promoted 'Hid.Name()'
[global::go.GoPromoted(Depth = 2)] internal static @string Name(this a6 recvᴛ) => recvᴛ.Hid.Name();
partial struct a7 {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logger Logger;
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Low Low;
    internal nint z;
}

// Go method set entry for the promoted 'Logger.Logf()' - provided ONLY by the embedded
// interface field in *a7's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Logf(this a7 recvᴛ, @string f, params ꓸꓸꓸany aʗp) => recvᴛ.Logger.Logf(f, aʗp);

// Go method set entry for the promoted 'Logger.Move()' - provided ONLY by the embedded
// interface field in *a7's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) Move(this a7 recvᴛ, nint dx, nint dy, ж<slice<nint>> into) => recvᴛ.Logger.Move(dx, dy, into);

// Go method set entry for the promoted 'Logger.Reset()' - provided ONLY by the embedded
// interface field in *a7's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static void Reset(this a7 recvᴛ) => recvᴛ.Logger.Reset();
partial struct a8 {
    /*embed*/ internal a1 a1;
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Low Low;
}

// Go method set entry for the promoted 'Logger.Logf()' - selected through an interface embedded
// below a struct embed of a8; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Logf(this a8 recvᴛ, @string f, params ꓸꓸꓸany aʗp) => recvᴛ.Logger.Logf(f, aʗp);

// Go method set entry for the promoted 'Logger.Move()' - selected through an interface embedded
// below a struct embed of a8; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Move(this a8 recvᴛ, nint dx, nint dy, ж<slice<nint>> into) => recvᴛ.Logger.Move(dx, dy, into);

// Go method set entry for the promoted 'Logger.Reset()' - selected through an interface embedded
// below a struct embed of a8; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static void Reset(this a8 recvᴛ) => recvᴛ.Logger.Reset();
partial struct g1<T> {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logger Logger;
    internal T v;
}
partial struct g2<T> {
    /*embed*/ internal g1<T> g1;
    internal T w;
}
partial struct p1 {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Pair<nint> Pair;
}
partial struct p2<A> {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Pair<A> Pair;
}

// Go method set entry for the promoted 'Pair.Key()' - provided ONLY by the embedded
// interface field in *p2's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static A Key<A>(this p2<A> recvᴛ) => recvᴛ.Pair.Key();

// Go method set entry for the promoted 'Pair.Put()' - provided ONLY by the embedded
// interface field in *p2's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static A Put<A>(this p2<A> recvᴛ, A arg1ᴛ) => recvᴛ.Pair.Put(arg1ᴛ);
partial struct rd {
    /*embed*/ public io_package.Reader Reader;
    internal nint n;
}
partial struct rw {
    /*embed*/ public io_package.ReadWriter ReadWriter;
}
partial struct own {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logger Logger;
}

// Go method set entry for the promoted 'Logger.Logf()' - provided ONLY by the embedded
// interface field in *own's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Logf(this own recvᴛ, @string f, params ꓸꓸꓸany aʗp) => recvᴛ.Logger.Logf(f, aʗp);

// Go method set entry for the promoted 'Logger.Move()' - provided ONLY by the embedded
// interface field in *own's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) Move(this own recvᴛ, nint dx, nint dy, ж<slice<nint>> into) => recvᴛ.Logger.Move(dx, dy, into);

// Go method set entry for the promoted 'Logger.Reset()' - provided ONLY by the embedded
// interface field in *own's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static void Reset(this own recvᴛ) => recvᴛ.Logger.Reset();

internal static partial @string Name(this ref own o) { return "own+"u8 + o.Logger.Name(); }

partial struct nested {
    /*embed*/ internal own own;
}

// Go method set entry for the promoted 'Logger.Logf()' - selected through an interface embedded
// below a struct embed of nested; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Logf(this nested recvᴛ, @string f, params ꓸꓸꓸany aʗp) => recvᴛ.Logger.Logf(f, aʗp);

// Go method set entry for the promoted 'Logger.Move()' - selected through an interface embedded
// below a struct embed of nested; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Move(this nested recvᴛ, nint dx, nint dy, ж<slice<nint>> into) => recvᴛ.Logger.Move(dx, dy, into);

// Go method set entry for the promoted 'Logger.Reset()' - selected through an interface embedded
// below a struct embed of nested; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static void Reset(this nested recvᴛ) => recvᴛ.Logger.Reset();

internal static void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void witnesses() {
    [GoFunc("witnesses.func1")] ж<lib.Log> it(@string s) => Ꮡ(new lib.Log(N: s));
    ref var x = ref heap<a1>(new a1(new lib.LogжLogger(it("a"))), out var Ꮡx);
    attempt("a1", [GoFunc("witnesses.func2")] () => {
        logs(builtin.widen<ж<a1>, lib.Logger>(slice<ж<a1>>([Ꮡx]), elemᴛ0 => new a1жLogger(elemᴛ0)));
        logs(slice<a1>([Ꮡx.Value]));
    });
    var itʗ1 = it;
    attempt("a2", [GoFunc("witnesses.func3")] () => {
        logs(builtin.widen<ж<a2>, lib.Logger>(slice<ж<a2>>([Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ1("b"))), 1))]), elemᴛ0 => new a2жLogger(elemᴛ0)));
        logs(slice<a2>([new(new a1(new lib.LogжLogger(itʗ1("c"))), 1)]));
    });
    var itʗ2 = it;
    attempt("a3", [GoFunc("witnesses.func4")] () => {
        logs(builtin.widen<ж<a3>, lib.Logger>(slice<ж<a3>>([Ꮡ(new a3(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ2("d"))), 1)), "y"))]), elemᴛ0 => new a3жLogger(elemᴛ0)));
        logs(slice<a3>([new(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ2("e"))), 1)), "y")]));
    });
    var itʗ3 = it;
    attempt("a4", [GoFunc("witnesses.func5")] () => {
        logs(builtin.widen<ж<a4>, lib.Logger>(slice<ж<a4>>([Ꮡ(new a4(new lib.Logged(Logger: new lib.LogжLogger(itʗ3("f")))))]), elemᴛ0 => new a4жLogger(elemᴛ0)));
        logs(slice<a4>([new(new lib.Logged(Logger: new lib.LogжLogger(itʗ3("g"))))]));
    });
    var itʗ4 = it;
    attempt("a5", [GoFunc("witnesses.func6")] () => {
        logs(builtin.widen<ж<a5>, lib.Logger>(slice<ж<a5>>([Ꮡ(new a5(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("h"))))))]), elemᴛ0 => new a5жLogger(elemᴛ0)));
        logs(slice<a5>([new(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("i")))))]));
    });
    var itʗ5 = it;
    attempt("a6", [GoFunc("witnesses.func7")] () => {
        fmt.Println(names<a6жNamerᴾ>(builtin.widen<ж<a6>, a6жNamerᴾ>(slice<ж<a6>>([Ꮡ(new a6(lib.NewHid(new lib_Logжhidden(itʗ5("j")))))]), elemᴛ0 => new a6жNamerᴾ(elemᴛ0)).ꓸꓸꓸ), names(slice<a6>([new(lib.NewHid(new lib_Logжhidden(itʗ5("k"))))]).ꓸꓸꓸ));
    });
    var itʗ6 = it;
    attempt("a8", [GoFunc("witnesses.func8")] () => {
        fmt.Println(names<a8жNamerᴾ>(builtin.widen<ж<a8>, a8жNamerᴾ>(slice<ж<a8>>([Ꮡ(new a8(new a1(new lib.LogжLogger(itʗ6("l"))), new lib.Low(N: 3)))]), elemᴛ0 => new a8жNamerᴾ(elemᴛ0)).ꓸꓸꓸ), names(slice<a8>([new(new a1(new lib.LogжLogger(itʗ6("l"))), new lib.Low(N: 4))]).ꓸꓸꓸ));
    });
    var itʗ7 = it;
    attempt("g1", [GoFunc("witnesses.func9")] () => {
        logs(builtin.widen<ж<g1<nint>>, lib.Logger>(slice<ж<g1<nint>>>([Ꮡ(new g1<nint>(new lib.LogжLogger(itʗ7("m")), 1))]), elemᴛ0 => new g1жLogger<nint>(elemᴛ0)));
        logs(slice<g1<@string>>([new(new lib.LogжLogger(itʗ7("n")), "s")]));
    });
    var itʗ8 = it;
    attempt("g2", [GoFunc("witnesses.func10")] () => {
        logs(builtin.widen<ж<g2<nint>>, lib.Logger>(slice<ж<g2<nint>>>([Ꮡ(new g2<nint>(new g1<nint>(new lib.LogжLogger(itʗ8("o")), 1), 2))]), elemᴛ0 => new g2жLogger<nint>(elemᴛ0)));
    });
    attempt("p1", [GoFunc("witnesses.func11")] () => {
        fmt.Println(keys(builtin.widen<ж<p1>, lib.Pair<nint>>(slice<ж<p1>>([Ꮡ(new p1(new kvжPair(Ꮡ(new kv(3)))))]), elemᴛ0 => new p1жPair(elemᴛ0)), (nint)9), keys(slice<p1>([new(new kvжPair(Ꮡ(new kv(4))))]), (nint)8));
    });
    attempt("p2", [GoFunc("witnesses.func12")] () => {
        fmt.Println(keys(builtin.widen<ж<p2<nint>>, lib.Pair<nint>>(slice<ж<p2<nint>>>([Ꮡ(new p2<nint>(new kvжPair(Ꮡ(new kv(5)))))]), elemᴛ0 => new p2жPair<nint>(elemᴛ0)), (nint)7), keys(slice<p2<nint>>([new(new kvжPair(Ꮡ(new kv(6))))]), (nint)6));
    });
    attempt("rd", [GoFunc("witnesses.func13")] () => {
        fmt.Println(drain(builtin.widen<ж<rd>, Δio.Reader>(slice<ж<rd>>([Ꮡ(new rd(new strings_ReaderжReader(strings.NewReader("hello")), 1))]), elemᴛ0 => new rdжReader(elemᴛ0))), drain(slice<rd>([new(new strings_ReaderжReader(strings.NewReader("abc")), 1)])));
    });
    attempt("rw", [GoFunc("witnesses.func14")] () => {
        fmt.Println(drain(builtin.widen<ж<rw>, Δio.Reader>(slice<ж<rw>>([Ꮡ(new rw(new bytes_BufferжReadWriter(bytes.NewBufferString("wxyz"))))]), elemᴛ0 => new rwжReader(elemᴛ0))));
    });
    var itʗ9 = it;
    attempt("own", [GoFunc("witnesses.func15")] () => {
        logs(builtin.widen<ж<own>, lib.Logger>(slice<ж<own>>([Ꮡ(new own(new lib.LogжLogger(itʗ9("q"))))]), elemᴛ0 => new ownжLogger(elemᴛ0)));
        logs(builtin.widen<ж<nested>, lib.Logger>(slice<ж<nested>>([Ꮡ(new nested(new own(new lib.LogжLogger(itʗ9("r")))))]), elemᴛ0 => new nestedжLogger(elemᴛ0)));
    });
    attempt("nil", [GoFunc("witnesses.func16")] () => {
        fmt.Println(names<a1жNamerᴾ>(builtin.widen<ж<a1>, a1жNamerᴾ>(slice<ж<a1>>([default]), elemᴛ0 => new a1жNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    });
    attempt("empty", [GoFunc("witnesses.func17")] () => {
        fmt.Println(names<a1жNamerᴾ>(builtin.widen<ж<a1>, a1жNamerᴾ>(slice<ж<a1>>([Ꮡ(new a1())]), elemᴛ0 => new a1жNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    });
    attempt("empty value", [GoFunc("witnesses.func18")] () => {
        fmt.Println(names(slice<a1>([new()]).ꓸꓸꓸ));
    });
    var y = Ꮡ(new a7(new lib.LogжLogger(it("s")), new lib.Low(N: 1), 2));
    var evalᴛ1 = y.Logger.Name();
    var evalᴛ2 = y.Low.Name();
    fmt.Println(y.z, evalᴛ1, evalᴛ2);
}

} // end main_package
