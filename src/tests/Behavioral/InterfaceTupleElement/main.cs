namespace go;

using fmt = fmt_package;
using lib = InterfaceTupleElement.lib_package;
using InterfaceTupleElement;

partial class main_package {

partial interface sealer :
    lib.LongSealer
{
}

internal static (sealer, error) get() {
    var (ᴛ1, ᴛ2) = lib.Initial();
    return (lib_LongSealerᴠsealer.ᐧFrom(ᴛ1), ᴛ2);
}

internal static partial @string use(sealer s, error err) { return fmt.Sprint(s.Overhead(), err); }

internal static partial void main() {
    sealer s = default;
    error err = default;
    var (ᴛ3, ᴛ4) = lib.Initial();
    (s, err) = (lib_LongSealerᴠsealer.ᐧFrom(ᴛ3), ᴛ4);
    fmt.Println("assign", s.Overhead(), err);

    sealer d = default;
    var (ᴛ5, ᴛ6) = lib.Initial();
    (d, var err2) = (lib_LongSealerᴠsealer.ᐧFrom(ᴛ5), ᴛ6);
    fmt.Println("define", d.Overhead(), err2);

    (var r, err) = get();
    fmt.Println("return", r.Overhead(), err);

    var (ᴛ7, ᴛ8) = lib.Initial();
    fmt.Println("argument", use(lib_LongSealerᴠsealer.ᐧFrom(ᴛ7), ᴛ8));

    ref var c = ref heap<sealer>(out var Ꮡc);
    [GoFunc("main.func1")] error load() {
        error e = default;
        var (ᴛ9, ᴛ10) = lib.Initial();
        (Ꮡc.ValueSlot, e) = (lib_LongSealerᴠsealer.ᐧFrom(ᴛ9), ᴛ10);
        return e;
    }
    fmt.Println("captured", load(), c.Overhead());

    var (aᴛ1, bᴛ1) = lib.Two();
    sealer a = lib_LongSealerᴠsealer.ᐧFrom(aᴛ1);
    sealer b = lib_LongSealerᴠsealer.ᐧFrom(bᴛ1);
    fmt.Println("var", a.Overhead(), b.Overhead());

    var (ᴛ11, ᴛ12) = lib.None();
    (s, err) = (lib_LongSealerᴠsealer.ᐧFrom(ᴛ11), ᴛ12);
    fmt.Println("nil", s == nil, err);

    lib.ShortSealer one = default;
    (one, err) = lib.Short();
    fmt.Println("identical", one.Overhead(), one.KeyPhase(), err);

    lib.LongSealer @long = default;
    (@long, err) = lib.Short();
    fmt.Println("embedded", @long.Overhead(), err);
}

} // end main_package
