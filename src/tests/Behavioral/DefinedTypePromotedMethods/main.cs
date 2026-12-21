namespace go;

using fmt = fmt_package;
using dtpmlib = global::go.go.dtpmlib_package;
using global::go.go;

partial class main_package {

partial struct Local /*global::go.go.dtpmlib_package.Outer*/;

// Go method set entry for 'Local.Bump()', which Outer promotes from an embedded field; Local is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Bump(this ref Local recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<Local, dtpmlib.Outer>(ref recvᴛ).Bump(s);

// Go method set entry for 'Local.Count()', which Outer promotes from an embedded field; Local is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Count(this Local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Local, dtpmlib.Outer>(ref recvᴛ).Count();

// Go method set entry for 'Local.Name()', which Outer promotes from an embedded field; Local is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Name(this ref Local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Local, dtpmlib.Outer>(ref recvᴛ).Name();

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
    fmt.Println(l.Count(), l.Name());

    var f = Ꮡl.Bump;
    f("value");
    fmt.Println(l.Count());

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡl.Bump, (@string)"defer", ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(l.Count());

    bumper b = new Localжbumper(Ꮡl);
    b.Bump("iface");
    fmt.Println(b.Count(), l.Count());

    var bumpL = ((Action<ж<Local>, @string>)(main_package.Bump));
    bumpL(Ꮡl, "expr");
    var countL = ((Func<Local, nint>)(main_package.Count));
    var countPL = ((Func<ж<Local>, nint>)([GoWrapper("(*Local).Count")] (p0) => main_package.Count(builtin.wrapperRecv(p0).Value)));
    fmt.Println(countL(l), countPL(Ꮡl));

    var bumpD = ((Action<ж<dtpmlib.D>, @string>)(global::go.go.dtpmlibᴛD.Bump));
    bumpD(Ꮡd, "expr");
    var countD = ((Func<dtpmlib.D, nint>)(global::go.go.dtpmlibᴛD.Count));
    var countPD = ((Func<ж<dtpmlib.D>, nint>)([GoWrapper("(*D).Count", "go/dtpmlib")] (p0) => global::go.go.dtpmlibᴛD.Count(builtin.wrapperRecv(p0).Value)));
    fmt.Println(countD(d), countPD(Ꮡd));

    any x = Ꮡd;
    var (_, isBumper) = x._<bumper>(ᐧ);
    var (_, isOwner) = x._<owner>(ᐧ);
    fmt.Println(isBumper, isOwner);
}

} // end main_package
