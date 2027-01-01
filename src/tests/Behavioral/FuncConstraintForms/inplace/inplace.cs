namespace go.FuncConstraintForms;

using fmt = fmt_package;
using lib = go.FuncConstraintForms.inplace.lib_package;
using System.Runtime.CompilerServices;
using go.FuncConstraintForms.inplace;

partial class inplace_package {

public delegate nint SF(FuncConstraintForms.inplace.lib_package.Over_type _);

internal static @string Name⁔(/*this*/ SF _) { return "sf"; }

partial struct m /*num:nint*/;

internal static nint M⁔(/*this*/ m x) { return (nint)x + 1; }

internal static nint decl(FuncConstraintForms.inplace.lib_package.Over_type s) { return s.N + 100; }

internal static partial void @try(@string n, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(n, "panic:", e);
        }
    }, ref ᒐ);
    fmt.Println(n, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void Run() {
    @try("lit", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func1")] () => lib.Over([GoFunc("Run.func1.1")] nint (FuncConstraintForms.inplace.lib_package.Over_type s) => s.N + 1));
    @try("defined", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2")] () => lib.Over(new SF([GoFunc("Run.func2.1")] (FuncConstraintForms.inplace.lib_package.Over_type s) => s.N + 2)));
    @try("decl", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func3")] () => lib.Over<Func<FuncConstraintForms.inplace.lib_package.Over_type, nint>>(decl));
    @try("make", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func4")] () => lib.Make<SF>()(new FuncConstraintForms.inplace.lib_package.Over_type(4)));
    @try("make plain", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func5")] () => lib.Make<Func<FuncConstraintForms.inplace.lib_package.Over_type, nint>>()(new FuncConstraintForms.inplace.lib_package.Over_type(5)));
    @try("ret", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func6")] () => lib.Ret([GoFunc("Run.func6.1")] FuncConstraintForms.inplace.lib_package.Ret_type () => new FuncConstraintForms.inplace.lib_package.Ret_type("x", "y")));
    @try("slices", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func7")] () => lib.Slices([GoFunc("Run.func7.1")] nint (slice<FuncConstraintForms.inplace.lib_package.Over_type> s) => {
            s[0].N = 9;
            return len(s) + s[0].N;
        }));
    @try("iface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func8")] () => lib.Iface([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func8.1")] nint (FuncConstraintForms.inplace.lib_package.Iface_v v) => v.M(), (m)4));
    @try("meth", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func9")] () => lib.Meth<SF, lib.Meth_FΔshapeDyn<SF>>(new SF([GoFunc("Run.func9.1")] (FuncConstraintForms.inplace.lib_package.Over_type s) => s.N)));
}

} // end inplace_package
