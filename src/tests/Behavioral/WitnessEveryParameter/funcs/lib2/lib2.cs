namespace go.WitnessEveryParameter.funcs;

using lib = go.WitnessEveryParameter.funcs.lib_package;
using go.WitnessEveryParameter.funcs;

partial class lib2_package {

public delegate nint G();

internal static partial nint Do⁔(/*this*/ G g) { return g() + 100; }

public static lib.Pool<G, lib.DoerΔshapeDyn<G>> Pool(nint n) { return lib.Put<G, lib.DoerΔshapeDyn<G>>(new G([GoFunc("Pool.func1")] () => n)); }
public static ж<lib.Mux<lib.Up, lib.HandlerΔshapeDyn<lib.Up>>> Mux(lib.Up u) { return lib.NewMux<lib.Up, lib.HandlerΔshapeDyn<lib.Up>>(u); }

} // end lib2_package
