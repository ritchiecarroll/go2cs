namespace go;

using fmt = fmt_package;
using dtpmlib = global::go.go.dtpmlib_package;
using global::go.go;

partial class main_package {

partial struct Local /*global::go.go.dtpmlib_package.Outer*/;

partial interface bumper {
    void Bump(@string _);
    nint Count();
}

partial interface owner {
    @string Own();
}

internal static void main() {
    ref var d = ref heap(new dtpmlib.D(), out var Ꮡd);
    d.Tag = "t";
    d.Bump("d");
    d.BumpTwice("twice");
    fmt.Println(d.Count(), d.Name(), d.Tag);

    var p = Ꮡd;
    p.Bump("ptr");
    fmt.Println(p.Count(), d.Count());

    ref var l = ref heap(new Local(), out var Ꮡl);
    l.Bump("local");
    fmt.Println(l.inner.Count(), l.Name());

    var f = Ꮡl.Bump;
    f("value");
    fmt.Println(l.inner.Count());

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡl.Value.Bump, (@string)"defer", ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(l.inner.Count());

    bumper b = new Localжbumper(Ꮡl);
    b.Bump("iface");
    fmt.Println(b.Count(), l.inner.Count());

    any x = Ꮡd;
    var (_, isBumper) = x._<bumper>(ᐧ);
    var (_, isOwner) = x._<owner>(ᐧ);
    fmt.Println(isBumper, isOwner);
}

} // end main_package
