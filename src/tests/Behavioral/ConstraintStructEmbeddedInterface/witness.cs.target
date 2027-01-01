namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using lib = ConstraintStructEmbeddedInterface.lib_package;
using Δio = io_package;
using strings = strings_package;
using ConstraintStructEmbeddedInterface;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static partial @string /*s*/ names<T, TΔNamer>(params variadic<T> xsʗp)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    @string s = default;
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        s += TΔNamer.Name(x) + ";"u8;
    }
    return s;
}

internal static partial void logs<T, TΔLogger>(slice<T> xs)
    where TΔLogger : struct, libꓸLoggerΔshape<T>
{
    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        ref var into = ref heap<slice<nint>>(out var Ꮡinto);
        var (n, err) = TΔLogger.Move(x, i, 5, Ꮡinto);
        fmt.Println(TΔLogger.Name(x), TΔLogger.Logf(x, "(%d,%v)", i, (@string)"z"), n, err, into);
        TΔLogger.Reset(x);
        fmt.Println(TΔLogger.Name(x));
    }
}

internal static partial slice<A> /*r*/ keys<A, T, TΔPair>(slice<T> xs, A a)
    where TΔPair : struct, libꓸPairΔshape<T, A>
{
    slice<A> r = default;
    a = a.ΔCopy();

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        r = append(r, TΔPair.Put(x, a), TΔPair.Key(x));
    }
    return r;
}

internal static partial @string /*s*/ drain<T, TΔReader>(slice<T> xs)
    where TΔReader : struct, ioꓸReaderΔshape<T>
{
    @string s = default;

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        var b = new slice<byte>(4);
        var (n, err) = TΔReader.Read(x, b);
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

internal static partial void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void witnesses() {
    [GoFunc("witnesses.func1")] ж<lib.Log> it(@string s) => Ꮡ(new lib.Log(N: s));
    ref var x = ref heap<a1>(new a1(new lib.LogжLogger(it("a"))), out var Ꮡx);
    attempt("a1", [GoFunc("witnesses.func2")] () => {
        logs<ж<a1>, a1жlibꓸLoggerΔshape>(slice<ж<a1>>([Ꮡx]));
        logs<a1, libꓸLoggerΔshapeOf<a1>>(slice<a1>([Ꮡx.Value]));
    });
    var itʗ1 = it;
    attempt("a2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func3")] () => {
        logs<ж<a2>, a2жlibꓸLoggerΔshape>(slice<ж<a2>>([Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ1("b"))), 1))]));
        logs<a2, libꓸLoggerΔshapeOf<a2>>(slice<a2>([new(new a1(new lib.LogжLogger(itʗ1("c"))), 1)]));
    });
    var itʗ2 = it;
    attempt("a3", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func4")] () => {
        logs<ж<a3>, a3жlibꓸLoggerΔshape>(slice<ж<a3>>([Ꮡ(new a3(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ2("d"))), 1)), "y"))]));
        logs<a3, libꓸLoggerΔshapeOf<a3>>(slice<a3>([new(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ2("e"))), 1)), "y")]));
    });
    var itʗ3 = it;
    attempt("a4", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func5")] () => {
        logs<ж<a4>, a4жlibꓸLoggerΔshape>(slice<ж<a4>>([Ꮡ(new a4(new lib.Logged(Logger: new lib.LogжLogger(itʗ3("f")))))]));
        logs<a4, libꓸLoggerΔshapeOf<a4>>(slice<a4>([new(new lib.Logged(Logger: new lib.LogжLogger(itʗ3("g"))))]));
    });
    var itʗ4 = it;
    attempt("a5", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func6")] () => {
        logs<ж<a5>, a5жlibꓸLoggerΔshape>(slice<ж<a5>>([Ꮡ(new a5(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("h"))))))]));
        logs<a5, libꓸLoggerΔshapeOf<a5>>(slice<a5>([new(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("i")))))]));
    });
    var itʗ5 = it;
    attempt("a6", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func7")] () => {
        fmt.Println(names<ж<a6>, lib.NamerΔshapeDyn<ж<a6>>>(slice<ж<a6>>([Ꮡ(new a6(lib.NewHid(new lib_Logжhidden(itʗ5("j")))))]).ꓸꓸꓸ), names<a6, lib.NamerΔshapeDyn<a6>>(slice<a6>([new(lib.NewHid(new lib_Logжhidden(itʗ5("k"))))]).ꓸꓸꓸ));
    });
    var itʗ6 = it;
    attempt("a8", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func8")] () => {
        fmt.Println(names<ж<a8>, lib.NamerΔshapeDyn<ж<a8>>>(slice<ж<a8>>([Ꮡ(new a8(new a1(new lib.LogжLogger(itʗ6("l"))), new lib.Low(N: 3)))]).ꓸꓸꓸ), names<a8, lib.NamerΔshapeDyn<a8>>(slice<a8>([new(new a1(new lib.LogжLogger(itʗ6("l"))), new lib.Low(N: 4))]).ꓸꓸꓸ));
    });
    var itʗ7 = it;
    attempt("g1", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func9")] () => {
        logs<ж<g1<nint>>, g1жlibꓸLoggerΔshape<nint>>(slice<ж<g1<nint>>>([Ꮡ(new g1<nint>(new lib.LogжLogger(itʗ7("m")), 1))]));
        logs<g1<@string>, libꓸLoggerΔshapeOf<g1<@string>>>(slice<g1<@string>>([new(new lib.LogжLogger(itʗ7("n")), "s")]));
    });
    var itʗ8 = it;
    attempt("g2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func10")] () => {
        logs<ж<g2<nint>>, g2жlibꓸLoggerΔshape<nint>>(slice<ж<g2<nint>>>([Ꮡ(new g2<nint>(new g1<nint>(new lib.LogжLogger(itʗ8("o")), 1), 2))]));
    });
    attempt("p1", [GoFunc("witnesses.func11")] () => {
        fmt.Println(keys<nint, ж<p1>, p1жlibꓸPairΔshape>(slice<ж<p1>>([Ꮡ(new p1(new kvжPair(Ꮡ(new kv(3)))))]), (nint)9), keys<nint, p1, libꓸPairΔshapeOf<p1, nint>>(slice<p1>([new(new kvжPair(Ꮡ(new kv(4))))]), (nint)8));
    });
    attempt("p2", [GoFunc("witnesses.func12")] () => {
        fmt.Println(keys<nint, ж<p2<nint>>, p2жlibꓸPairΔshape<nint>>(slice<ж<p2<nint>>>([Ꮡ(new p2<nint>(new kvжPair(Ꮡ(new kv(5)))))]), (nint)7), keys<nint, p2<nint>, libꓸPairΔshapeOf<p2<nint>, nint>>(slice<p2<nint>>([new(new kvжPair(Ꮡ(new kv(6))))]), (nint)6));
    });
    attempt("rd", [GoFunc("witnesses.func13")] () => {
        fmt.Println(drain<ж<rd>, rdжioꓸReaderΔshape>(slice<ж<rd>>([Ꮡ(new rd(new strings_ReaderжReader(strings.NewReader("hello")), 1))])), drain<rd, ioꓸReaderΔshapeOf<rd>>(slice<rd>([new(new strings_ReaderжReader(strings.NewReader("abc")), 1)])));
    });
    attempt("rw", [GoFunc("witnesses.func14")] () => {
        fmt.Println(drain<ж<rw>, rwжioꓸReaderΔshape>(slice<ж<rw>>([Ꮡ(new rw(new bytes_BufferжReadWriter(bytes.NewBufferString("wxyz"))))])));
    });
    var itʗ9 = it;
    attempt("own", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("witnesses.func15")] () => {
        logs<ж<own>, ownжlibꓸLoggerΔshape>(slice<ж<own>>([Ꮡ(new own(new lib.LogжLogger(itʗ9("q"))))]));
        logs<ж<nested>, nestedжlibꓸLoggerΔshape>(slice<ж<nested>>([Ꮡ(new nested(new own(new lib.LogжLogger(itʗ9("r")))))]));
    });
    attempt("nil", [GoFunc("witnesses.func16")] () => {
        fmt.Println(names<ж<a1>, lib.NamerΔshapeDyn<ж<a1>>>(slice<ж<a1>>([default]).ꓸꓸꓸ));
    });
    attempt("empty", [GoFunc("witnesses.func17")] () => {
        fmt.Println(names<ж<a1>, lib.NamerΔshapeDyn<ж<a1>>>(slice<ж<a1>>([Ꮡ(new a1())]).ꓸꓸꓸ));
    });
    attempt("empty value", [GoFunc("witnesses.func18")] () => {
        fmt.Println(names<a1, lib.NamerΔshapeDyn<a1>>(slice<a1>([new()]).ꓸꓸꓸ));
    });
    var y = Ꮡ(new a7(new lib.LogжLogger(it("s")), new lib.Low(N: 1), 2));
    var evalᴛ1 = y.Logger.Name();
    var evalᴛ2 = y.Low.Name();
    fmt.Println(y.z, evalᴛ1, evalᴛ2);
}

} // end main_package
