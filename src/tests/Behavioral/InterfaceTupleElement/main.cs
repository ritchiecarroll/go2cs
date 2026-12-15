namespace go;

using fmt = fmt_package;
using lib = InterfaceTupleElement.lib_package;
using InterfaceTupleElement;

partial class main_package {

partial interface sealer :
    lib.LongSealer
{
}

internal static (sealer, error) get() { return lib.Initial(); }

internal static @string use(sealer s, error err) { return fmt.Sprint(s.Overhead(), err); }

internal static void main() {
    sealer s = default;
    error err = default;
    (s, err) = lib.Initial();
    fmt.Println("assign", s.Overhead(), err);

    sealer d = default;
    (d, var err2) = lib.Initial();
    fmt.Println("define", d.Overhead(), err2);

    (var r, err) = get();
    fmt.Println("return", r.Overhead(), err);

    var (ᴛ1, ᴛ2) = lib.Initial();
    fmt.Println("argument", use(lib_LongSealerᴠsealer.ᐧFrom(ᴛ1), ᴛ2));

    ref var c = ref heap<sealer>(out var Ꮡc);
    [GoFunc("main.func1")] error load() {
        error e = default;
        (Ꮡc.ValueSlot, e) = lib.Initial();
        return e;
    }
    fmt.Println("captured", load(), c.Overhead());

    var (aᴛ1, bᴛ1) = lib.Two();
    sealer a = lib_LongSealerᴠsealer.ᐧFrom(aᴛ1);
    sealer b = lib_LongSealerᴠsealer.ᐧFrom(bᴛ1);
    fmt.Println("var", a.Overhead(), b.Overhead());

    (s, err) = lib.None();
    fmt.Println("nil", s == nil, err);

    lib.ShortSealer one = default;
    (one, err) = lib.Short();
    fmt.Println("identical", one.Overhead(), one.KeyPhase(), err);

    lib.LongSealer @long = default;
    (@long, err) = lib.Short();
    fmt.Println("embedded", @long.Overhead(), err);
}

} // end main_package
