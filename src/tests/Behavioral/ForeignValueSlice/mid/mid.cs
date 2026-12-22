namespace go.ForeignValueSlice;

using lib = go.ForeignValueSlice.lib_package;
using time = time_package;
using fmt = fmt_package;
using go.ForeignValueSlice;

partial class mid_package {

public delegate @string Name();

internal static partial @string String⁔(/*this*/ Name n) { return "n:"u8 + n(); }

public static @string Of(@string s) { return lib.Names<Name, NameᴠlibꓸfmtꓸStringerΔshape>(new Name([GoFunc("Of.func1")] () => s)) + lib.Names<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second); }

public partial interface Pass_S /*dyn*/ {
    @string String();
}

public static partial @string Pass<S, SΔPass_S, SΔlibꓸStringer>(S s)
    where SΔPass_S : struct, Pass_SΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{ return lib.Names<S, SΔlibꓸStringer>(s); }

public static Func<time.Duration, @string> Value() { return lib.Names<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>; }

} // end mid_package
