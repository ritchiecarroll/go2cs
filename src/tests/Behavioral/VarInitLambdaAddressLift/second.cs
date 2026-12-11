namespace go;

using fmt = fmt_package;

partial class main_package {

[GoLazy] partial class lazyᴛsecond { internal static Func<@string> second = [GoFunc("init.func18")] () => {
    ref var err = ref heap<error>(out var Ꮡerr);
    ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
    setErr(ref (Ꮡerr).DerefOrNull());
    makeMap(ref (Ꮡm).DerefOrNull());
    return fmt.Sprint(err, " ", m);
}; }

} // end main_package
