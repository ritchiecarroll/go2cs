global using alias = go.ConstraintStructEmbeddedInterface.lib_package.Logger;

namespace go;

using fmt = fmt_package;
using lib = ConstraintStructEmbeddedInterface.lib_package;
using ConstraintStructEmbeddedInterface;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial slice<T> gather<T, TΔNamer>(slice<T> xs, T x)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Print(TΔNamer.Name(x), " ");
    return append(xs, x.ΔCopy());
}

partial struct shelf<T, TΔLogger>
    where TΔLogger : struct, libꓸLoggerΔshape<T>
{
    internal slice<T> xs;
}

internal static partial void print⁔<T, TΔLogger>(/*this*/ ref shelf<T, TΔLogger> s)
    where TΔLogger : struct, libꓸLoggerΔshape<T>
{
    foreach (var (i, vᴛ1) in range(s.xs)) {
        var x = vᴛ1.ΔCopy();

        ref var into = ref heap<slice<nint>>(out var Ꮡinto);
        var (n, err) = TΔLogger.Move(x, i, 1, Ꮡinto);
        fmt.Println(TΔLogger.Name(x), TΔLogger.Logf(x, "%d;", n), n, err);
        TΔLogger.Reset(x);
    }
}

partial struct keyed<A, T, TΔPair>
    where TΔPair : struct, libꓸPairΔshape<T, A>
{
    internal slice<T> xs;
}

internal static partial slice<A> /*r*/ swap⁔<A, T, TΔPair>(/*this*/ ref keyed<A, T, TΔPair> k, A a)
    where TΔPair : struct, libꓸPairΔshape<T, A>
{
    slice<A> r = default;
    a = a.ΔCopy();

    foreach (var (_, vᴛ1) in range(k.xs)) {
        var x = vᴛ1.ΔCopy();

        r = append(r, TΔPair.Put(x, a), TΔPair.Key(x));
    }
    return r;
}

partial struct Namer {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Namer ΔNamer;
}

partial struct viaAlias {
    /*embed*/ internal alias alias;
    internal nint n;
}

partial struct @in {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logged Logged;
}

partial struct @out {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Logger Logger;
}

partial struct @is {
    /*embed*/ internal @in @in;
}

partial struct @params {
    /*embed*/ internal ж<@out> @out;
    /*embed*/ internal hid hid;
}

partial struct hid {
    internal nint x;
}

partial interface @lock {
    @string Name();
}

internal static partial @string held<T>(T x)
    where T : @lock
{ return x.Name(); }

internal static void pairs() {
    [GoFunc("pairs.func1")] ж<lib.Log> it(@string s) => Ꮡ(new lib.Log(N: s));
    var itʗ1 = it;
    attempt("gather", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func2")] () => {
        fmt.Println(len(gather<ж<a1>, lib.NamerΔshapeDyn<ж<a1>>>(slice<ж<a1>>([]), Ꮡ(new a1(new lib.LogжLogger(itʗ1("a")))))), len(gather<ж<a2>, lib.NamerΔshapeDyn<ж<a2>>>(default, Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ1("b"))), 1)))), len(gather<ж<a3>, lib.NamerΔshapeDyn<ж<a3>>>(default, Ꮡ(new a3(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ1("c"))), 1)), "y")))));
        fmt.Println(len(gather<ж<a4>, lib.NamerΔshapeDyn<ж<a4>>>(default, Ꮡ(new a4(new lib.Logged(Logger: new lib.LogжLogger(itʗ1("d"))))))), len(gather<ж<a5>, lib.NamerΔshapeDyn<ж<a5>>>(default, Ꮡ(new a5(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ1("e")))))))), len(gather<ж<a6>, lib.NamerΔshapeDyn<ж<a6>>>(default, Ꮡ(new a6(lib.NewHid(new lib_Logжhidden(itʗ1("f"))))))));
        fmt.Println(len(gather<ж<a8>, lib.NamerΔshapeDyn<ж<a8>>>(default, Ꮡ(new a8(new a1(new lib.LogжLogger(itʗ1("g"))), new lib.Low(N: 3))))), len(gather<ж<g2<nint>>, lib.NamerΔshapeDyn<ж<g2<nint>>>>(default, Ꮡ(new g2<nint>(new g1<nint>(new lib.LogжLogger(itʗ1("h")), 1), 2)))), len(gather<ж<nested>, lib.NamerΔshapeDyn<ж<nested>>>(default, Ꮡ(new nested(new own(new lib.LogжLogger(itʗ1("i"))))))));
        fmt.Println(len(gather<a1, lib.NamerΔshapeDyn<a1>>(default, new a1(new lib.LogжLogger(itʗ1("j"))))), len(gather<a6, lib.NamerΔshapeDyn<a6>>(default, new a6(lib.NewHid(new lib_Logжhidden(itʗ1("k")))))), len(gather<g2<nint>, lib.NamerΔshapeDyn<g2<nint>>>(default, new g2<nint>(new g1<nint>(new lib.LogжLogger(itʗ1("l")), 1), 2))));
        fmt.Println(len(gather<ж<Namer>, lib.NamerΔshapeDyn<ж<Namer>>>(default, Ꮡ(new Namer(new lib.LogжNamer(itʗ1("m")))))), len(gather<Namer, lib.NamerΔshapeDyn<Namer>>(default, new Namer(new lib.LogжNamer(itʗ1("n"))))), len(gather<ж<viaAlias>, lib.NamerΔshapeDyn<ж<viaAlias>>>(default, Ꮡ(new viaAlias(new lib.LogжLogger(itʗ1("o")), 1)))));
    });
    var itʗ2 = it;
    attempt("keywords", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func3")] () => {
        fmt.Println(len(gather<ж<@is>, lib.NamerΔshapeDyn<ж<@is>>>(default, Ꮡ(new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("s")))))))), len(gather<@is, lib.NamerΔshapeDyn<@is>>(default, new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("t"))))))));
        fmt.Println(len(gather<ж<@params>, lib.NamerΔshapeDyn<ж<@params>>>(default, Ꮡ(new @params(@out: Ꮡ(new @out(new lib.LogжLogger(itʗ2("u")))))))), show<isжNamerᴾ>(Ꮡ(new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("v"))))))), show<paramsжNamerᴾ>(Ꮡ(new @params(@out: Ꮡ(new @out(new lib.LogжLogger(itʗ2("w"))))))));
        fmt.Println(held<isжlockᴾ>(Ꮡ(new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("v"))))))), held<outжlockᴾ>(Ꮡ(new @out(new lib.LogжLogger(itʗ2("w"))))), held<Logжlockᴾ>(itʗ2("x")));
        (Ꮡ(new shelf<ж<@is>, @isжlibꓸLoggerΔshape>(slice<ж<@is>>([Ꮡ(new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("x"))))))])))).print();
        (Ꮡ(new shelf<ж<@params>, @paramsжlibꓸLoggerΔshape>(slice<ж<@params>>([Ꮡ(new @params(@out: Ꮡ(new @out(new lib.LogжLogger(itʗ2("y"))))))])))).print();
        logs<ж<@is>, @isжlibꓸLoggerΔshape>(slice<ж<@is>>([Ꮡ(new @is(new @in(new lib.Logged(Logger: new lib.LogжLogger(itʗ2("z"))))))]));
        logs<ж<@params>, @paramsжlibꓸLoggerΔshape>(slice<ж<@params>>([Ꮡ(new @params(@out: Ꮡ(new @out(new lib.LogжLogger(itʗ2("0"))))))]));
    });
    var itʗ3 = it;
    attempt("lib gather", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func4")] () => {
        fmt.Println(len(gather<ж<lib.Logged>, lib.NamerΔshapeDyn<ж<lib.Logged>>>(default, Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ3("p")))))), len(gather<lib.Logged, lib.NamerΔshapeOf<lib.Logged>>(default, new lib.Logged(Logger: new lib.LogжLogger(itʗ3("q"))))));
        ref var h = ref heap<lib.Hid>(lib.NewHid(new lib_Logжhidden(itʗ3("r"))), out var Ꮡh);
        fmt.Println(len(gather<ж<lib.Hid>, lib.NamerΔshapeDyn<ж<lib.Hid>>>(default, Ꮡh)), len(gather<lib.Hid, lib.NamerΔshapeOf<lib.Hid>>(default, h)));
    });
    var itʗ4 = it;
    attempt("shelf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func5")] () => {
        (Ꮡ(new shelf<ж<a1>, a1жlibꓸLoggerΔshape>(slice<ж<a1>>([Ꮡ(new a1(new lib.LogжLogger(itʗ4("a"))))])))).print();
        (Ꮡ(new shelf<ж<a3>, a3жlibꓸLoggerΔshape>(slice<ж<a3>>([Ꮡ(new a3(Ꮡ(new a2(new a1(new lib.LogжLogger(itʗ4("c"))), 1)), "y"))])))).print();
        (Ꮡ(new shelf<ж<a5>, a5жlibꓸLoggerΔshape>(slice<ж<a5>>([Ꮡ(new a5(Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("e"))))))])))).print();
        (Ꮡ(new shelf<ж<g2<@string>>, g2жlibꓸLoggerΔshape<@string>>(slice<ж<g2<@string>>>([Ꮡ(new g2<@string>(new g1<@string>(new lib.LogжLogger(itʗ4("h")), "1"), "2"))])))).print();
        (Ꮡ(new shelf<a2, libꓸLoggerΔshapeOf<a2>>(slice<a2>([new(new a1(new lib.LogжLogger(itʗ4("b"))), 1)])))).print();
        (Ꮡ(new shelf<ж<viaAlias>, viaAliasжlibꓸLoggerΔshape>(slice<ж<viaAlias>>([Ꮡ(new viaAlias(new lib.LogжLogger(itʗ4("o")), 1))])))).print();
        (Ꮡ(new shelf<ж<lib.Logged>, libꓸLoggedжlibꓸLoggerΔshape>(slice<ж<lib.Logged>>([Ꮡ(new lib.Logged(Logger: new lib.LogжLogger(itʗ4("p"))))])))).print();
    });
    attempt("keyed", [GoFunc("pairs.func6")] () => {
        fmt.Println((Ꮡ(new keyed<nint, ж<p1>, p1жlibꓸPairΔshape>([Ꮡ(new p1(new kvжPair(Ꮡ(new kv(3)))))]))).swap(9), (Ꮡ(new keyed<nint, ж<p2<nint>>, p2жlibꓸPairΔshape<nint>>([Ꮡ(new p2<nint>(new kvжPair(Ꮡ(new kv(5)))))]))).swap(7));
    });
    attempt("nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func7")] () => {
        gather<ж<a1>, lib.NamerΔshapeDyn<ж<a1>>>(slice<ж<a1>>([]), (ж<a1>)(nil));
    });
    attempt("empty", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func8")] () => {
        gather<ж<a1>, lib.NamerΔshapeDyn<ж<a1>>>(slice<ж<a1>>([]), Ꮡ(new a1()));
    });
    attempt("nil hop", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func9")] () => {
        gather<ж<a3>, lib.NamerΔshapeDyn<ж<a3>>>(slice<ж<a3>>([]), Ꮡ(new a3()));
    });
}

} // end main_package
