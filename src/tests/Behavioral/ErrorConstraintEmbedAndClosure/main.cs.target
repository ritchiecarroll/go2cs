namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = ErrorConstraintEmbedAndClosure.lib_package;
using ErrorConstraintEmbedAndClosure;

partial class main_package {

partial struct wrapErr {
    /*embed*/ internal error error;
}

partial struct codeErr {
    /*embed*/ internal error error;
    internal nint code;
}

internal static error Unwrap(this ref codeErr c) { return c.error; }

partial struct deepErr {
    /*embed*/ internal wrapErr wrapErr;
}

partial struct mine<E, EΔerror>
    where EΔerror : struct, errorΔshape<E>
{
    internal E v;
}

internal static partial @string text<E, EΔerror>(this mine<E, EΔerror> m)
    where EΔerror : struct, errorΔshape<E>
{ return EΔerror.Error(m.v); }

internal static partial @string own<E>(E v)
    where E : error
{ return v.Error(); }

internal static void main() {
    lib.Errs<ж<wrapErr>, lib.errorΔshapeDyn<ж<wrapErr>>> a = default;
    a.Add(Ꮡ(new wrapErr(errors.New("one"))));
    a.Add(Ꮡ(new wrapErr(errors.New("two"))));
    fmt.Println(a.Texts(), a.Find(fmt.Errorf("x: %w"u8, Ꮡ(new wrapErr(errors.New("in"))))), a.Find(errors.New("no")));

    lib.Errs<ж<codeErr>, lib.errorΔshapeDyn<ж<codeErr>>> b = default;
    b.Add(Ꮡ(new codeErr(errors.New("code"), 3)));
    fmt.Println(b.Texts(), b.Find(new codeErrжerror(Ꮡ(new codeErr(errors.New("in"), 4)))));

    fmt.Println(lib.Text<wrapErrжerrorᴾ>(Ꮡ(new wrapErr(errors.New("func")))), lib.Text<deepErrжerrorᴾ>(Ꮡ(new deepErr(new wrapErr(errors.New("deep"))))));
    fmt.Println(new mine<ж<wrapErr>, wrapErrжerrorΔshape>(Ꮡ(new wrapErr(errors.New("mine")))).text(), own<deepErrжerrorᴾ>(Ꮡ(new deepErr(new wrapErr(errors.New("own"))))));

    closures();
}

} // end main_package
