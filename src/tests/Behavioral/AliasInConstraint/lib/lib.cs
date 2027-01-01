global using Shower = go.AliasInConstraint.lib_package.Showerᴛ1;

namespace go.AliasInConstraint;

partial class lib_package {

partial interface Showerᴛ1 /*dyn*/ {
    @string Show();
}

partial interface Shown :
    Shower
{
}

public static partial @string /*r*/ Shows<S, SΔShower>(slice<S> xs)
    where SΔShower : struct, ShowerΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔShower.Show(x);
    }
    return r;
}

public static partial @string Showns<S, SΔShown>(slice<S> xs)
    where SΔShown : struct, ShownΔshape<S>
{ return Shows<S, ShowerΔshapeViaShown<S, SΔShown>>(xs); }

partial struct own /*@string*/;

internal static @string Show⁔(/*this*/ own o) { return "own "u8 + ((@string)o); }

public static partial @string Own() { return Showns<own, ShownΔshapeOf<own>>(slice<own>([(@string)"a", (@string)"b"])); }

} // end lib_package
