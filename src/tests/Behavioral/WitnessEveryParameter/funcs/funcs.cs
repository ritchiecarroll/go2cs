namespace go.WitnessEveryParameter;

using fmt = fmt_package;
using lib = go.WitnessEveryParameter.funcs.lib_package;
using lib2 = go.WitnessEveryParameter.funcs.lib2_package;
using go.WitnessEveryParameter.funcs;

partial class funcs_package {

public delegate @string H(@string _);

internal static @string Name⁔(/*this*/ H _) { return "H"; }

public delegate nint F();

internal static partial nint Do⁔(/*this*/ F f) { return f() * 2; }

partial struct both {
    internal ж<lib.Mux<H, lib.HandlerΔshapeDyn<H>>> m;
    internal lib.Pool<F, lib.DoerΔshapeDyn<F>> p;
}

public static void Run() {
    ref var m = ref heap(new lib.Mux<H, lib.HandlerΔshapeDyn<H>>(), out var Ꮡm);
    Ꮡm.Add([GoFunc("Run.func1")] (@string s) => s + "!"u8);
    fmt.Println(m.Run("x"));
    ж<lib.Mux<H, lib.HandlerΔshapeDyn<H>>> q = lib.NewMux<H, lib.HandlerΔshapeDyn<H>>();
    q.Add([GoFunc("Run.func2")] (@string s) => s + "?"u8).Add((H)(default));
    var b = new both(q, lib.Put<F, lib.DoerΔshapeDyn<F>>(new F([GoFunc("Run.func3")] () => 4)));
    b.m = lib.NewMux<H, lib.HandlerΔshapeDyn<H>>(new H([GoFunc("Run.func4")] (@string s) => "n"u8 + s));
    fmt.Println(b.m.Run("y"), b.p.Go());
    ж<lib.Mux<lib.Up, lib.HandlerΔshapeDyn<lib.Up>>> u = lib.Ups;
    fmt.Println(u.Run("a"));
    u = lib.Of([GoFunc("Run.func5")] (@string s) => "o"u8 + s);
    fmt.Println(u.Run("b"));
    u = lib2.Mux([GoFunc("Run.func6")] (@string s) => "m"u8 + s);
    u.Add([GoFunc("Run.func7")] (@string s) => "2"u8 + s);
    fmt.Println(u.Run("c"));
    u = lib.NewMux<lib.Up, lib.HandlerΔshapeDyn<lib.Up>>();
    fmt.Println(u.Run("d") == ""u8);
    lib.Pool<lib2.G, lib.DoerΔshapeDyn<lib2.G>> g = lib2.Pool(5);
    g = (lib.Pool<lib2.G, lib.DoerΔshapeDyn<lib2.G>>)g;
    fmt.Println(g.Go(), lib.Do<lib2.G, lib.DoerΔshapeDyn<lib2.G>>(new lib2.G[]{[GoFunc("Run.func8")] () => 1}.slice()), lib.Do<F, lib.DoerΔshapeDyn<F>>(new F[]{[GoFunc("Run.func9")] () => 1, [GoFunc("Run.func10")] () => 2}.slice()));
    fmt.Println(lib.RunIt<lib.SF, lib.SealedΔshapeDyn<lib.SF>>(new lib.SF([GoFunc("Run.func11")] () => 1)), new lib.Keep<lib.SF, lib.SealedΔshapeDyn<lib.SF>>([GoFunc("Run.func12")] () => 2).Run());
    var qʗ1 = q;
    func([GoFunc("Run.func13")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func13.1")] () => {
            fmt.Println(recover() != nil);
        }, ref ᒐ);
        qʗ1.Run("nil");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end funcs_package
