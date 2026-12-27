namespace go.ForeignValueTypeConstraint.lib;

using fmt = fmt_package;
using lib = go.ForeignValueTypeConstraint.lib_package;
using go.ForeignValueTypeConstraint;

partial class mid_package {

public static @string Report<S, SΔStringer, SΔlibꓸStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(lib.Size<S, SΔlibꓸStringer>(s), " ", lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()));
}

public static @string All<S, SΔStringer, SΔlibꓸStringer>(params variadic<S> ssʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    var ss = ssʗp.slice();

    return fmt.Sprint(lib.Size<S, SΔlibꓸStringer>(ss[0]), " ", lib.Variadic<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ss, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>()).ꓸꓸꓸ), lib.Variadic<fmt.Stringer>(((any)(ss[0].ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>(), ((any)(ss[1].ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>()), lib.Join<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ss, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>())));
}

public static S Pick<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    return (lib.First<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ss, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>())) switch { { } ᴛv => ᴛv._<S>(), _ => default! });
}

public static (nint, S) Tail<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    return (lib.Last<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ss, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>())) switch { var ᴛr => (ᴛr.Item1, ᴛr.Item2 switch { { } ᴛv => ᴛv._<S>(), _ => default! }) });
}

public static S Keep<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    var (_, s) = (lib.Last<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ss, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>())) switch { var ᴛr => (ᴛr.Item1, ᴛr.Item2 switch { { } ᴛv => ᴛv._<S>(), _ => default! }) });

    return s;
}

public static (Func<S, @string>, Funcꓸꓸꓸ<S, @string>, Func<slice<S>, (nint, S)>) Funcs<S, SΔStringer, SΔlibꓸStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(s);
    return (global::go.golib.GoFuncValue.Of<Func<S, @string>>("ForeignValueTypeConstraint/lib.Name[S]", [GoWrapper("Name[...]", "ForeignValueTypeConstraint/lib")] (S ᴛ0) => lib.Name<fmt.Stringer>(((any)(ᴛ0).OrTypedNilOf())?._<fmt.Stringer>())), global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<S, @string>>("ForeignValueTypeConstraint/lib.Variadic[S]", [GoWrapper("Variadic[...]", "ForeignValueTypeConstraint/lib")] (variadic<S> ᴛ0) => lib.Variadic<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ᴛ0.slice(), elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>()).ꓸꓸꓸ)), global::go.golib.GoFuncValue.Of<Func<slice<S>, (nint, S)>>("ForeignValueTypeConstraint/lib.Last[S]", [GoWrapper("Last[...]", "ForeignValueTypeConstraint/lib")] (slice<S> ᴛ0) => (lib.Last<fmt.Stringer>(builtin.widen<S, fmt.Stringer>(ᴛ0, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<fmt.Stringer>())) switch { var ᴛr => (ᴛr.Item1, ᴛr.Item2 switch { { } ᴛv => ᴛv._<S>(), _ => default! }) })));
}

} // end mid_package
