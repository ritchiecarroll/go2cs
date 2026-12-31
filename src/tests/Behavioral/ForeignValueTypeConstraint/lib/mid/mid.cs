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

    return fmt.Sprint(lib.Size<S, SΔlibꓸStringer>(ss[0]), " ", lib.Variadic<S, SΔlibꓸStringer>(ss.ꓸꓸꓸ), lib.Variadic<S, SΔlibꓸStringer>(ss[0].ΔCopy(), ss[1].ΔCopy()), lib.Join<S, SΔlibꓸStringer>(ss));
}

public static S Pick<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    return lib.First<S, SΔlibꓸStringer>(ss);
}

public static (nint, S) Tail<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    return lib.Last<S, SΔlibꓸStringer>(ss);
}

public static S Keep<S, SΔStringer, SΔlibꓸStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(ss[0]);
    var (_, s) = lib.Last<S, SΔlibꓸStringer>(ss);

    return s;
}

public static (Func<S, @string>, Funcꓸꓸꓸ<S, @string>, Func<slice<S>, (nint, S)>) Funcs<S, SΔStringer, SΔlibꓸStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    _ = lib.Size<S, SΔlibꓸStringer>(s);
    return (global::go.golib.GoFuncValue.Of<Func<S, @string>>("ForeignValueTypeConstraint/lib.Name[S]", [GoWrapper("Name[...]", "ForeignValueTypeConstraint/lib")] (S ᴛ0) => lib.Name<fmt.Stringer>(((any)(ᴛ0).OrTypedNilOf())?._<fmt.Stringer>())), lib.Variadic<S, SΔlibꓸStringer>, lib.Last<S, SΔlibꓸStringer>);
}

} // end mid_package
