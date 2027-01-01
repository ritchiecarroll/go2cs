namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = FuncResultShapes.lib_package;
using FuncResultShapes;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface Backend {
    @string Name();
}

partial struct Local {
    public @string N;
}

public static @string Name(this ref Local l) { return "local "u8 + l.N; }

partial struct Other {
    public nint N;
}

public static @string Name(this ref Other o) { return fmt.Sprint("other ", o.N); }

partial struct Val {
    public nint N;
}

public static @string Name(this Val v) { return fmt.Sprint("val ", v.N); }

partial struct factory {
    internal @string prefix;
}

internal static ж<Local> Make(this factory f, @string n) { return Ꮡ(new Local(f.prefix + n)); }

public static ж<Local> Create(@string n) { return Ꮡ(new Local(n)); }

public static ж<Local> Next(ж<Local> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    return Ꮡ(new Local(l.N + "+"u8));
}

internal static partial void show(Backend b) { fmt.Printf("%T %s\n"u8, b, b.Name()); }

internal static partial Backend one<B>(Func<@string, B> f)
    where B : Backend
{ return f("one"); }

internal static partial Backend three<B>(Func<@string, nint, map<@string, nint>, B> f)
    where B : Backend
{ return f("three", 2, default); }

internal static partial Backend nine<B>(Func<nint, nint, nint, nint, nint, nint, nint, nint, nint, B> f)
    where B : Backend
{
    return f(1, 2, 3, 4, 5, 6, 7, 8, 9);
}

internal static partial Backend variadic<B>(Funcꓸꓸꓸ<@string, B> f)
    where B : Backend
{ return f("a", "b"); }

internal static partial Backend fixedAndVariadic<B>(Funcꓸꓸꓸ<@string, nint, (B, error)> f)
    where B : Backend
{
    var (b, _) = f("p", 1, 2);
    return b;
}

internal static partial Backend pointer<B>(Func<ж<nint>, B> f)
    where B : Backend
{ return f(@new<nint>()); }

internal static partial Backend callback<B>(Func<Func<nint, @string>, B> f)
    where B : Backend
{
    return f([GoFunc("callback[...].func1")] (nint i) => fmt.Sprint(i));
}

internal static partial Backend typed<C, B>(C c, Func<C, B> f)
    where B : Backend
{ return f(c); }

internal static partial Backend inside<C, B>(slice<C> c, Func<slice<C>, map<@string, C>, B> f)
    where B : Backend
{ return f(c, default); }

internal static partial (Backend, error) typedError<C, B, BΔBackend>(C c, Func<C, (B, error)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ1, ᴛ2) = f(c);
    return (((any)(ᴛ1).OrTypedNilOf())?._<Backend>(), ᴛ2);
}

internal static partial (Backend, error) withError<B, BΔBackend>(Func<@string, nint, (B, error)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ3, ᴛ4) = f("err", 2);
    return (((any)(ᴛ3).OrTypedNilOf())?._<Backend>(), ᴛ4);
}

internal static partial (Backend, bool) withBool<B, BΔBackend>(Func<@string, (B, bool)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ5, ᴛ6) = f("bool");
    return (((any)(ᴛ5).OrTypedNilOf())?._<Backend>(), ᴛ6);
}

internal static partial (Backend, bool) plainBool<B, BΔBackend>(Func<(B, bool)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ7, ᴛ8) = f();
    return (((any)(ᴛ7).OrTypedNilOf())?._<Backend>(), ᴛ8);
}

internal static partial (nint, Backend) second<B, BΔBackend>(Func<(nint, B)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ9, ᴛ10) = f();
    return (ᴛ9, ((any)(ᴛ10).OrTypedNilOf())?._<Backend>());
}

internal static partial (error, Backend) errorFirst<B, BΔBackend>(Func<@string, (error, B)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ11, ᴛ12) = f("last");
    return (ᴛ11, ((any)(ᴛ12).OrTypedNilOf())?._<Backend>());
}

internal static partial (Backend, nint, error) triple<B, BΔBackend>(Func<(B, nint, error)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ13, ᴛ14, ᴛ15) = f();
    return (((any)(ᴛ13).OrTypedNilOf())?._<Backend>(), ᴛ14, ᴛ15);
}

internal static partial (Backend, Backend) twice<B, BΔBackend>(Func<@string, (B, B)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ16, ᴛ17) = f("twice");
    return (((any)(ᴛ16).OrTypedNilOf())?._<Backend>(), ((any)(ᴛ17).OrTypedNilOf())?._<Backend>());
}

internal static partial (Backend, nint, Backend) both<A, B, AΔBackend, BΔBackend>(Func<@string, (A, nint, B)> f)
    where AΔBackend : struct, BackendΔshape<A>
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ18, ᴛ19, ᴛ20) = f("both");
    return (((any)(ᴛ18).OrTypedNilOf())?._<Backend>(), ᴛ19, ((any)(ᴛ20).OrTypedNilOf())?._<Backend>());
}

internal static partial (Backend, Backend) mixed<A, B, AΔBackend, BΔBackend>(Func<(A, B)> f)
    where AΔBackend : struct, BackendΔshape<A>
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ21, ᴛ22) = f();
    return (((any)(ᴛ21).OrTypedNilOf())?._<Backend>(), ((any)(ᴛ22).OrTypedNilOf())?._<Backend>());
}

internal static partial Backend through<B>(Func<B, B> f, B b)
    where B : Backend
{ return f(b); }

internal static partial Backend throughError<B>(Func<B, (B, error)> f, B b)
    where B : Backend
{
    var (r, _) = f(b);
    return r;
}

internal static partial Backend throughSecond<B>(Func<B, (nint, B)> f, B b)
    where B : Backend
{
    var (_, r) = f(b);
    return r;
}

internal static bool isNil<B>(Func<@string, B> f) { return f == nil; }

internal static bool isNilVariadic<B>(Funcꓸꓸꓸ<@string, (B, error)> f) { return f == nil; }

internal static Func<@string, Backend> later<B>(Func<@string, B> f)
    where B : Backend
{
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("later[...].func1")] (@string n) => f(n);
}

internal static partial void each<B, BΔBackend>(params variadic<Func<@string, B>> fsʗp)
    where BΔBackend : struct, BackendΔshape<B>
{
    var fs = fsʗp.sslice();

    foreach (var (_, f) in range(fs)) {
        show(((any)(f("each")).OrTypedNilOf())?._<Backend>());
    }
}

internal static partial void twoFuncs<A, B>(Func<@string, A> f, Func<@string, B> g)
    where A : Backend
    where B : Backend
{
    show(f("first"));
    show(g("second"));
}

internal static partial B same<B>(Func<@string, B> f) { return f("same"); }

internal delegate B maker<B>(@string n);

internal static partial Backend named<B, BΔBackend>(maker<B> f)
    where BΔBackend : struct, BackendΔshape<B>
{ return ((any)(f("named")).OrTypedNilOf())?._<Backend>(); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string typedˢ = "typed"u8;
private static readonly @string openˢ = "open"u8;

internal static void parameters() {
    show(one<Backend>(builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(one(builtin.widenResult<@string, ж<Local>, Backend>([GoFunc("parameters.func1")] ж<Local> (@string n) => Ꮡ(new Local(n + "!"u8)), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(one([GoFunc("parameters.func2")] Val (@string n) => new Val(len(n))));
    show(one<Backend>(builtin.widenResult<@string, ж<Local>, Backend>([GoWrapper("factory.Make-fm")] (@string p1) => new factory("m").Make(p1), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(three(builtin.widenResult<@string, nint, map<@string, nint>, ж<Local>, Backend>([GoFunc("parameters.func3")] ж<Local> (@string n, nint k, map<@string, nint> m) => Ꮡ(new Local(fmt.Sprint(n, k, m == nil))), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(nine(builtin.widenResult<nint, nint, nint, nint, nint, nint, nint, nint, nint, ж<Local>, Backend>([GoFunc("parameters.func4")] ж<Local> (nint a, nint bΔ1, nint c, nint d, nint e, nint g, nint h, nint i, nint j) => Ꮡ(new Local(fmt.Sprint(a + bΔ1 + c + d + e + g + h + i, j))), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(variadic(builtin.widenVariadicResult<@string, ж<Local>, Backend>([GoFunc("parameters.func5")] ж<Local> (params ꓸꓸꓸstring nʗp) => {
        var n = nʗp.slice();
        return Ꮡ(new Local(fmt.Sprint(n)));
    }, elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(fixedAndVariadic(builtin.widenVariadicResult<@string, nint, (ж<Local>, error), (Backend, error)>([GoFunc("parameters.func6")] (ж<Local>, error) (@string p, params ꓸꓸꓸnint nʗp) => {
        var n = nʗp.slice();
        return (Ꮡ(new Local(fmt.Sprint(p, n))), default);
    }, elemᴛ0 => (new LocalжBackend(elemᴛ0.Item1), elemᴛ0.Item2))));
    show(pointer(builtin.widenResult<ж<nint>, ж<Local>, Backend>([GoFunc("parameters.func7")] ж<Local> (ж<nint> n) => {
        n.Value = 5;
        return Ꮡ(new Local(fmt.Sprint(n.Value)));
    }, elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(callback(builtin.widenResult<Func<nint, @string>, ж<Local>, Backend>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("parameters.func8")] ж<Local> (Func<nint, @string> g) => Ꮡ(new Local(g(7))), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(typed<@string, Backend>(typedˢ, builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ1 => new LocalжBackend(elemᴛ1))));
    show(inside(slice<nint>([1]), builtin.widenResult<slice<nint>, map<@string, nint>, ж<Local>, Backend>([GoFunc("parameters.func9")] ж<Local> (slice<nint> c, map<@string, nint> m) => Ꮡ(new Local(fmt.Sprint(c, m == nil))), elemᴛ1 => new LocalжBackend(elemᴛ1))));
    var (b, err) = typedError<@string, ж<Local>, LocalжBackendΔshape>(openˢ, [GoFunc("parameters.func10")] (ж<Local>, error) (@string n) => (Ꮡ(new Local(n)), errors.New("e")));
    show(b);
    fmt.Println(err);
    (b, err) = typedError<ж<nint>, ж<Local>, LocalжBackendΔshape>(nil, [GoFunc("parameters.func11")] (ж<nint> n) => (Ꮡ(new Local(fmt.Sprint(n == nil))), default));
    show(b);
    fmt.Println(err);
}

internal static void results() {
    var (b, err) = withError<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func1")] (ж<Local>, error) (@string n, nint k) => (Ꮡ(new Local(fmt.Sprint(n, k))), errors.New("e")));
    show(b);
    fmt.Println(err);
    (b, var ok) = withBool<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func2")] (ж<Local>, bool) (@string n) => (Ꮡ(new Local(n)), true));
    show(b);
    fmt.Println(ok);
    (b, ok) = plainBool<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func3")] (ж<Local>, bool) () => (Ꮡ(new Local("plain")), true));
    show(b);
    fmt.Println(ok);
    (var i, b) = second<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func4")] (nint, ж<Local>) () => (3, Ꮡ(new Local("second"))));
    show(b);
    fmt.Println(i);
    (err, b) = errorFirst<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func5")] (error, ж<Local>) (@string n) => (default, Ꮡ(new Local(n))));
    show(b);
    fmt.Println(err);
    (b, i, err) = triple<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func6")] (ж<Local>, nint, error) () => (Ꮡ(new Local("triple")), 4, default));
    show(b);
    fmt.Println(i, err);
    (b, var c) = twice<ж<Local>, LocalжBackendΔshape>([GoFunc("results.func7")] (ж<Local>, ж<Local>) (@string n) => (Ꮡ(new Local(n)), Ꮡ(new Local(n + "2"u8))));
    show(b);
    show(c);
    (b, i, c) = both<ж<Local>, ж<Other>, LocalжBackendΔshape, OtherжBackendΔshape>([GoFunc("results.func8")] (ж<Local>, nint, ж<Other>) (@string n) => (Ꮡ(new Local(n)), 7, Ꮡ(new Other(len(n)))));
    show(b);
    fmt.Println(i);
    show(c);
    (b, c) = mixed<Val, ж<Other>, BackendΔshapeOf<Val>, OtherжBackendΔshape>([GoFunc("results.func9")] (Val, ж<Other>) () => (new Val(1), Ꮡ(new Other(2))));
    show(b);
    show(c);
    one(builtin.widenResult<@string, ж<Local>, Backend>([GoFunc("results.func10")] ж<Local> (@string n) => default, elemᴛ0 => new LocalжBackend(elemᴛ0)));
}

internal static void takesAndReturns() {
    show(through<LocalжBackendᴾ>((Δp0) => Next(Δp0), Ꮡ(new Local("a"))));
    show(through<LocalжBackendᴾ>([GoFunc("takesAndReturns.func1")] LocalжBackendᴾ (LocalжBackendᴾ lΔp) => {
        var l = (ж<Local>)lΔp;
        return Ꮡ(new Local(l.N + "!"u8));
    }, Ꮡ(new Local("a"))));
    show(throughError<LocalжBackendᴾ>([GoFunc("takesAndReturns.func2")] (LocalжBackendᴾ, error) (LocalжBackendᴾ lΔp) => {
        var l = (ж<Local>)lΔp;
        return (Next(l), default);
    }, Ꮡ(new Local("b"))));
    show(throughError<LocalжBackendᴾ>([GoFunc("takesAndReturns.func3")] (LocalжBackendᴾ, error) (LocalжBackendᴾ lΔp) => { ж<Local> r = default; error err = default; GoFrame ᒐ = default; try {
        var l = (ж<Local>)lΔp;
        defer([GoFunc("takesAndReturns.func3.1")] () => {
            err = default;
        }, ref ᒐ);
        r = l;
        goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (r, err); }, Ꮡ(new Local("c"))));
    show(throughSecond<LocalжBackendᴾ>([GoFunc("takesAndReturns.func4")] (nint, LocalжBackendᴾ) (LocalжBackendᴾ lΔp) => {
        var l = (ж<Local>)lΔp;
        if (l.N == ""u8) {
            return (0, default);
        }
        return (1, Next(l));
    }, Ꮡ(new Local("d"))));
}

internal static partial void functions() {
    Func<@string, ж<Local>> none = default;
    fmt.Println(isNil(none), isNil<ж<Local>>(default), isNil<ж<Local>>(Create), isNilVariadic<ж<Local>>(default));
    show(later<Backend>(builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ0 => new LocalжBackend(elemᴛ0)))("later"));
    show(later<Backend>(builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ0 => new LocalжBackend(elemᴛ0)))("written"));
    var value = global::go.golib.GoFuncValue.Of<Func<Func<@string, ж<Local>>, Backend>>("go2cs/FuncResultShapes.one[*go2cs/FuncResultShapes.Local]", [GoWrapper("one[...]")] (Func<@string, ж<Local>> ᴛ0) => one<Backend>(builtin.widenResult<@string, ж<Local>, Backend>(ᴛ0, elemᴛ0 => new LocalжBackend(elemᴛ0))));
    show(value(Create));
    each<ж<Local>, LocalжBackendΔshape>(Create, Create);
    twoFuncs<Backend, Backend>(builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ0 => new LocalжBackend(elemᴛ0)), builtin.widenResult<@string, ж<Other>, Backend>([GoFunc("functions.func1")] ж<Other> (@string n) => Ꮡ(new Other(len(n))), elemᴛ1 => new OtherжBackend(elemᴛ1)));
    show(new LocalжBackend(same<ж<Local>>(Create)));
    fmt.Println(same<ж<Local>>(Create).N);
    show(named<ж<Local>, LocalжBackendΔshape>(new maker<ж<Local>>(Create)));
    nint calls = 0;
    [GoFunc("functions.func2")] Func<@string, ж<Local>> pick() {
        calls++;
        return Create;
    }
    show(one(builtin.widenResult<@string, ж<Local>, Backend>(pick(), elemᴛ0 => new LocalжBackend(elemᴛ0))));
    fmt.Println(calls);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string libˢ = "lib"u8;

internal static void otherPackage() {
    var (b, err) = lib.Make<@string, ж<Local>, lib.BackendΔshapeDyn<ж<Local>>>(libˢ, [GoFunc("otherPackage.func1")] (ж<Local>, error) (@string n) => (Ꮡ(new Local(n)), default));
    show(lib_BackendᴠBackend.ᐧFrom(b));
    fmt.Println(err);
    show(lib_BackendᴠBackend.ᐧFrom(lib.Named<ж<Local>, lib.BackendΔshapeDyn<ж<Local>>>([GoFunc("otherPackage.func2")] (@string n, nint k) => (Ꮡ(new Local(fmt.Sprint(n, k))), default))));
    show(lib_BackendᴠBackend.ᐧFrom(lib.Spread<ж<Local>, lib.BackendΔshapeDyn<ж<Local>>>([GoFunc("otherPackage.func3")] ж<Local> (@string p, params ꓸꓸꓸnint nʗp) => {
        var n = nʗp.slice();
        return Ꮡ(new Local(fmt.Sprint(p, n)));
    })));
}

internal static void main() {
    _ = (any)new Other();
    _ = (any)new Val();
    parameters();
    results();
    takesAndReturns();
    functions();
    otherPackage();
}

} // end main_package
