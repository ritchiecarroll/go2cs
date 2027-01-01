namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Module {
    error Close();
}

partial interface Caller {
    @string Call(nint n);
}

partial interface Named {
    @string Name();
}

[GoTypeArgs("T")] internal delegate @string bound<T, TΔModule>(T _Δp0, nint _Δp1)
    where TΔModule : struct, ModuleΔshape<T>
;

internal static any current;

internal static partial @string Call<T, TΔModule>(this bound<T, TΔModule> f, nint n)
    where TΔModule : struct, ModuleΔshape<T>
{
    var m = current._<T>();

    return fmt.Sprint(f(m, n), " ", TΔModule.Close(m));
}

internal static @string Name<T, TΔModule>(this bound<T, TΔModule> f)
    where TΔModule : struct, ModuleΔshape<T>
{ return fmt.Sprintf("bound to %T"u8, (@new<T>().ValueSlot).OrTypedNilOf()); }

internal static Caller bind<T, TΔModule>(Func<T, nint, @string> f)
    where TΔModule : struct, ModuleΔshape<T>
{ return new boundᴠCaller<T, TΔModule>((f is {} fnᴛ1 ? new bound<T, TΔModule>(fnᴛ1) : null)); }

internal static Named describe<T, TΔModule>(bound<T, TΔModule> f)
    where TΔModule : struct, ModuleΔshape<T>
{ return new boundᴠNamed<T, TΔModule>(f); }

internal delegate @string both<K, T>(K _Δp0, T _Δp1)
    where T : Module
;

internal static partial @string Call<K, T>(this both<K, T> f, nint n)
    where T : Module
{
    K key = builtin.GoZero<K>();

    return fmt.Sprint(f(key, current._<T>()), n);
}

internal static Caller pair<K, T>(both<K, T> f)
    where T : Module
{ return new bothᴠCaller<K, T>(f); }

partial struct @file {
    internal @string name;
}

internal static error Close(this ref @file f) { return fmt.Errorf("closed %s"u8, f.name); }

partial struct door /*num:nint*/;

internal static error Close(this door d) { return default; }

internal static partial void main() {
    current = Ꮡ(new @file("a"));
    var c = bind<ж<@file>, @fileжModuleΔshape>([GoFunc("main.func1")] (ж<@file> f, nint n) => fmt.Sprint(f.name, n));
    fmt.Println(c.Call(3));

    var (named, ok) = c._<Named>(ᐧ);
    fmt.Println(ok, named.Name());

    var (_, isFile) = c._ᶠ<bound<ж<@file>, @fileжModuleΔshape>>(ᐧ);
    var (_, isDoor) = c._ᶠ<bound<door, ModuleΔshapeOf<door>>>(ᐧ);
    fmt.Println(isFile, isDoor);

    current = (door)4;
    fmt.Println(bind<door, ModuleΔshapeOf<door>>([GoFunc("main.func2")] (door d, nint n) => fmt.Sprint((nint)d + n)).Call(5));
    fmt.Println(describe<door, ModuleΔshapeOf<door>>([GoFunc("main.func3")] (door _Δp0, nint _Δp1) => "").Name());
    fmt.Println(pair([GoFunc("main.func4")] (@string k, door d) => fmt.Sprintf("%q %d "u8, k, d)).Call(6));

    Caller direct = new boundᴠCaller<door, ModuleΔshapeOf<door>>(new bound<door, ModuleΔshapeOf<door>>([GoFunc("main.func5")] (door d, nint n) => fmt.Sprint(n, d)));
    fmt.Println(direct.Call(7));

    var calls = new Caller[]{new bothᴠCaller<nint, door>(new both<nint, door>([GoFunc("main.func6")] (nint k, door d) => fmt.Sprint(k, d, " "))), direct}.slice();
    foreach (var (i, call) in range(calls)) {
        fmt.Println(call.Call(i));
    }
}

} // end main_package
