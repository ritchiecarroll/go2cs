namespace go.FuncConstraintForms;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class unnamed_package {

public partial struct call_type /*dyn*/ {
    public nint N;
}

internal static partial nint call<F>(F f)
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<call_type, nint>>(f)(new call_type(5)); }
internal static partial @string ret<F>(F f)
    where F : /* ~func() struct{A string; B string} */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<Run_func_R0>>(f)().A + global::go.golib.GoFuncConversion.As<Func<Run_func_R0>>(f)().B; }
internal partial interface ifc_m /*dyn*/ {
    nint M();
}

internal static partial nint ifc<F>(F f, ifc_m m)
    where F : /* ~func(interface{M() int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<ifc_m, nint>>(f)(m); }
internal static F mk<F>(nint k)
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<F>(new Func<call_type, nint>([GoFunc("mk[...].func1")] (call_type s) => s.N * k));
}

public delegate nint Fn(call_type _);
partial struct T /*num:nint*/;

internal static nint M⁔(/*this*/ T t) { return (nint)t; }

partial struct H<F>
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{
    internal F f;
}

internal static partial nint Do⁔<F>(/*this*/ H<F> h)
    where F : /* ~func(struct{N int}) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<call_type, nint>>(h.f)(new call_type(2)); }

internal partial struct Run_func_R0 /*dyn*/ {
    public @string A, B;
}

public static partial void Run() {
    fmt.Println(call([GoFunc("Run.func1")] nint (call_type s) => s.N + 1), call(new Fn([GoFunc("Run.func2")] (call_type s) => s.N)));
    fmt.Println(ret([GoFunc("Run.func3")] Run_func_R0 () => new Run_func_R0("a", "b")));
    fmt.Println(ifc([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func4")] nint (ifc_m m) => m.M() * 2, (T)4));
    fmt.Println(mk<Fn>(3)(new call_type(4)), new H<Fn>(mk<Fn>(5)).Do());
}

} // end unnamed_package
