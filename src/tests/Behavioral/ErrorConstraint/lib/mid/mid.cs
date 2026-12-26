namespace go.ErrorConstraint.lib;

using lib = go.ErrorConstraint.lib_package;
using go.ErrorConstraint;

partial class mid_package {

partial struct MidErr {
    public nint A, B;
}

internal static @string Error⁔(/*this*/ ref MidErr m) { return "mid"; }

public static @string Via<T, TΔerror, TΔlibꓸerror>(T e)
    where TΔerror : struct, errorΔshape<T>
    where TΔlibꓸerror : struct, lib.errorΔshape<T>
{
    e = e.ΔCopy();

    return lib.Show<error>(((any)(e.ΔCopy()).OrTypedNilOf())?._<error>()) + "/"u8 + lib.NewBox<T, TΔlibꓸerror>(e).Text();
}

public static @string Own() {
    return lib.Show<MidErrжerrorᴾ>(Ꮡ(new MidErr())) + lib.Zero<ж<lib.LibErr>, lib.errorΔshapeDyn<ж<lib.LibErr>>>() + lib.NewBox<ж<MidErr>, lib.errorΔshapeDyn<ж<MidErr>>>(Ꮡ(new MidErr())).Text();
}

partial struct Holder<E, EΔerror, EΔlibꓸerror>
    where EΔerror : struct, errorΔshape<E>
    where EΔlibꓸerror : struct, lib.errorΔshape<E>
{
    /*embed*/ public go.ErrorConstraint.lib_package.Box<E, EΔlibꓸerror> Box;
}

internal static @string Put⁔<E, EΔerror, EΔlibꓸerror>(/*this*/ ref Holder<E, EΔerror, EΔlibꓸerror> h, E e)
    where EΔerror : struct, errorΔshape<E>
    where EΔlibꓸerror : struct, lib.errorΔshape<E>
{
    h.Box.Add(e);
    return h.Box.Text();
}

} // end mid_package
