namespace go.ForeignValueSlice;

using lib = go.ForeignValueSlice.lib_package;
using fmt = fmt_package;
using time = time_package;
using go.ForeignValueSlice;

partial class mid_package {

public delegate @string Name();

internal static partial @string String⁔(/*this*/ Name n) { return "n:"u8 + n(); }

public static @string Of(@string s) { return lib.Names<Name, lib.fmtꓸStringerΔshapeDyn<Name>>(new Name([GoFunc("Of.func1")] () => s)) + lib.Names<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second); }

public partial interface Pass_S /*dyn*/ {
    @string String();
}

public static partial @string Pass<S, SΔPass_S, SΔlibꓸStringer>(S s)
    where SΔPass_S : struct, Pass_SΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{ return lib.Names<S, SΔlibꓸStringer>(s); }

public static Func<time.Duration, @string> Value() { return lib.Names<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>; }

public static readonly ж<Func<time.Duration, @string>> ᏑShowDur = new StaticBox<Func<time.Duration, @string>>(global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0))));
public static ref Func<time.Duration, @string> ShowDur => ref ((StaticBox<Func<time.Duration, @string>>)ᏑShowDur).ValueSlot;

public static readonly ж<Func<Level, @string>> ᏑShowLevel = new StaticBox<Func<Level, @string>>(lib.Show<Level>);
public static ref Func<Level, @string> ShowLevel => ref ((StaticBox<Func<Level, @string>>)ᏑShowLevel).ValueSlot;

public static readonly ж<map<@string, Func<time.Duration, @string>>> ᏑTable = new StaticBox<map<@string, Func<time.Duration, @string>>>(new map<@string, Func<time.Duration, @string>>{["show"] = global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0))), ["print"] = lib.Printed<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>});
public static ref map<@string, Func<time.Duration, @string>> Table => ref ((StaticBox<map<@string, Func<time.Duration, @string>>>)ᏑTable).ValueSlot;

partial struct Level /*num:nint*/;

internal static @string String⁔(/*this*/ Level l) { return fmt.Sprint("L", (nint)l); }

public static partial @string Twice<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return SΔStringer.String(s) + fmt.Sprintf(" %T"u8, lib.Wrap(s));
}

} // end mid_package
