namespace go.PredeclaredNameFolder;

using fmt = fmt_package;
using code = go.PredeclaredNameFolder.Δerror.code_package;
using go.PredeclaredNameFolder.Δerror;

partial class error_package {

partial struct E {
    public code.Code C;
}

internal static @string Error⁔(/*this*/ ref E e) { return fmt.Sprint("code ", (nint)e.C); }

public static error New(code.Code c) { return new Eжerror(Ꮡ(new E(c))); }

} // end error_package
