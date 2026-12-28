namespace go.FuncConstraintForms.inplace;

partial class lib_package {

public partial struct Over_type /*dyn*/ {
    public nint N;
}

public static partial nint Over<F>(F f)
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<Over_type, nint>>(f)(new Over_type(7)); }

public static F Make<F>()
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<F>(new Func<Over_type, nint>([GoFunc("Make[...].func1")] (Over_type s) => s.N * 2));
}

public static partial @string Ret<F>(F f)
    where F : /* ~func() struct{A string; B string} */ global::System.Delegate
{
    var r = global::go.golib.GoFuncConversion.As<Func<Ret_type>>(f)();
    return r.A + r.B;
}

public static partial nint Slices<F>(F f)
    where F : /* ~func([]struct{N int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<slice<Over_type>, nint>>(f)([new(1), new(2)]); }

public partial interface Iface_v /*dyn*/ {
    nint M();
}

public static partial nint Iface<F>(F f, Iface_v v)
    where F : /* ~func(interface{M() int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<Iface_v, nint>>(f)(v); }

public partial interface Meth_F /*dyn*/ {
    //  Type constraints: ~func(struct{ N int }) int
    // Derived operators: none
    @string Name();
}

public static partial @string Meth<F, FΔMeth_F>(F f)
    where F : /* interface{~func(struct{N int}) int} */ global::System.Delegate
    where FΔMeth_F : struct, Meth_FΔshape<F>
{
    return FΔMeth_F.Name(f) + ((@string)(rune)('0' + global::go.golib.GoFuncConversion.As<Func<Over_type, nint>>(f)(new Over_type(3))));
}

public partial struct Ret_type /*dyn*/ {
    public @string A, B;
}

} // end lib_package
