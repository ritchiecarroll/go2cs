namespace go.FuncConstraintForms;

using fmt = fmt_package;

partial class methods_package {

partial interface Meth {
    //  Type constraints: ~func(int) int
    // Derived operators: none
    @string Name();
    (nint, error) Twice(nint n);
}
public delegate nint A(nint _);
public delegate nint B(nint _);

internal static @string Name⁔(/*this*/ A a) { return "A"; }
internal static partial (nint, error) Twice⁔(/*this*/ A a, nint n) { return (a(a(n)), default); }
internal static @string Name⁔(/*this*/ B b) { return fmt.Sprint("B", b == nil); }
internal static (nint, error) Twice⁔(/*this*/ B b, nint n) { return (0, fmt.Errorf("no %d"u8, n)); }

internal static partial @string use<F, FΔMeth>(F f, nint n)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{
    var (v, err) = FΔMeth.Twice(f, n);
    var fʗ1 = f.ΔReceiver();
    var g = [GoWrapper("use[...].func1")] () => FΔMeth.Name(fʗ1);
    return fmt.Sprint(FΔMeth.Name(f), global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(n), v, err, g());
}
internal partial interface inline_F /*dyn*/ {
    //  Type constraints: ~func(int) int
    // Derived operators: none
    @string Name();
}

internal static partial @string inline<F, FΔinline_F>(F f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔinline_F : struct, inline_FΔshape<F>
{
    return FΔinline_F.Name(f) + fmt.Sprint(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(1));
}
internal static @string pass<F, FΔMeth>(F f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{ return inline<F, inline_FΔshapeViaMeth<F, FΔMeth>>(f) + named<F, named_NΔshapeViaMeth<F, FΔMeth>>(f); }
internal partial interface named_N /*dyn*/ {
    @string Name();
}

internal static partial @string named<N, NΔnamed_N>(N n)
    where NΔnamed_N : struct, named_NΔshape<N>
{ return NΔnamed_N.Name(n); }
internal static F mk<F>(Func<nint, nint> g)
    where F : /* interface{~func(int) int} */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<F>(g); }

internal static partial @string nilf<F, FΔMeth>()
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{
    F f = builtin.GoZero<F>();
    return FΔMeth.Name(f);
}

partial struct Holder<F, FΔMeth>
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{
    internal F f;
}

internal static partial @string Do⁔<F, FΔMeth>(/*this*/ Holder<F, FΔMeth> h)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{ return FΔMeth.Name(h.f) + fmt.Sprint(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(h.f)(3)); }
internal static void Set⁔<F, FΔMeth>(/*this*/ ref Holder<F, FΔMeth> h, Func<nint, nint> f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{ h.f = global::go.golib.GoFuncConversion.As<F>(f); }

internal static partial @string iface<F, FΔMeth>(F f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔMeth : struct, MethΔshape<F>
{
    named_N n = ((any)(f).OrTypedNilOf())?._<named_N>();
    var (_, ok) = ((any)(f).OrTypedNilOf())._ᶠ<A>(ᐧ);
    return n.Name() + fmt.Sprintf("%T %v"u8, (f).OrTypedNilOf(), ok);
}

public static partial void Run() {
    var a = new A([GoFunc("Run.func1")] (nint n) => n + 1);
    var b = new B([GoFunc("Run.func2")] (nint n) => n * 2);
    fmt.Println(use<A, MethΔshapeDyn<A>>(a, 1), use<B, MethΔshapeDyn<B>>(b, 5));
    fmt.Println(inline<A, inline_FΔshapeDyn<A>>(a), pass<A, MethΔshapeDyn<A>>(a), pass<B, MethΔshapeDyn<B>>(b));
    fmt.Println(mk<A>([GoFunc("Run.func3")] (nint n) => -n)(4), nilf<B, MethΔshapeDyn<B>>());
    var h = new Holder<B, MethΔshapeDyn<B>>(b);
    fmt.Println(h.Do());
    h.Set([GoFunc("Run.func4")] (nint n) => 7);
    fmt.Println(h.Do(), iface<A, MethΔshapeDyn<A>>(a), iface<B, MethΔshapeDyn<B>>(b));
}

} // end methods_package
