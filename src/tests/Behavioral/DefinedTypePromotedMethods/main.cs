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

public partial struct holder {
    /*embed*/ public global::go.go.dtpmlib_package.Holder Holder;
}

// Go method set entry for the promoted 'Holder.Hid()'
[global::go.GoPromoted(Depth = 2)] internal static @string Hid(this holder recvᴛ) => recvᴛ.Holder.Hid();

partial struct DHolder /*holder*/;

// Go method set entry for 'DHolder.Hid()', which holder promotes from an embedded field; DHolder is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Hid(this DHolder recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DHolder, holder>(ref recvᴛ).Holder.Hid();

public partial struct pointerHolder {
    /*embed*/ public ж<global::go.go.dtpmlib_package.Holder> Holder;
    internal nint n;
}

// Go method set entry for the promoted 'Holder.Value.Hid()'
[global::go.GoPromoted(Depth = 2)] internal static @string Hid(this pointerHolder recvᴛ) => recvᴛ.Holder.Value.Hid();

partial struct DPointerHolder /*pointerHolder*/;

// Go method set entry for 'DPointerHolder.Hid()', which pointerHolder promotes from an embedded field; DPointerHolder is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Hid(this DPointerHolder recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DPointerHolder, pointerHolder>(ref recvᴛ).Holder.Value.Hid();

public partial struct failure {
    /*embed*/ public global::go.go.dtpmlib_package.Failure Failure;
}

// Go method set entry for the promoted 'Failure.Error()' - selected through an interface embedded
// below a struct embed of failure; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Error(this failure recvᴛ) => recvᴛ.Failure.Error();

partial struct DFailure /*failure*/;

// Go method set entry for 'DFailure.Error()', which failure promotes from an embedded field; DFailure is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Error(this DFailure recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DFailure, failure>(ref recvᴛ).Failure.Error();

public partial struct wrapped {
    /*embed*/ public global::go.go.dtpmlib_package.Wrapped Wrapped;
}

// Go method set entry for the promoted 'Wrapped.Hid()'
[global::go.GoPromoted(Depth = 3)] internal static @string Hid(this wrapped recvᴛ) => recvᴛ.Wrapped.Hid();

partial struct DWrapped /*wrapped*/;

// Go method set entry for 'DWrapped.Hid()', which wrapped promotes from an embedded field; DWrapped is defined over it.
[global::go.GoPromoted(Depth = 3)] public static @string Hid(this DWrapped recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DWrapped, wrapped>(ref recvᴛ).Wrapped.Hid();

public partial struct shown {
    /*embed*/ public global::go.go.dtpmlib_package.Shown Shown;
}

partial struct DShown /*shown*/;

// Go method set entry for 'DShown.Label()', which shown promotes from an embedded field; DShown is defined over it.
[global::go.GoPromoted(Depth = 3)] public static @string Label(this DShown recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DShown, shown>(ref recvᴛ).Label();

public partial struct twice {
    /*embed*/ internal holder holder;
}

// Go method set entry for the promoted 'holder.Hid()'
[global::go.GoPromoted(Depth = 3)] internal static @string Hid(this twice recvᴛ) => recvᴛ.holder.Hid();

partial struct DTwice /*twice*/;

// Go method set entry for 'DTwice.Hid()', which twice promotes from an embedded field; DTwice is defined over it.
[global::go.GoPromoted(Depth = 3)] public static @string Hid(this DTwice recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DTwice, twice>(ref recvᴛ).holder.Holder.Hid();

partial struct DDirect /*global::go.go.dtpmlib_package.Holder*/;

// Go method set entry for 'DDirect.Hid()', which Holder promotes from an embedded field; DDirect is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Hid(this DDirect recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DDirect, dtpmlib.Holder>(ref recvᴛ).Hid();

partial struct DOverCell /*global::go.go.dtpmlib_package.OverCell*/;

partial struct DOverHidden /*global::go.go.dtpmlib_package.OverHidden*/;

partial struct DOverPointer /*global::go.go.dtpmlib_package.OverPointer*/;

partial struct DOverDeep /*global::go.go.dtpmlib_package.OverDeep*/;

// Go method set entry for 'DOverDeep.Bump()', which OverDeep promotes from an embedded field; DOverDeep is defined over it.
[global::go.GoPromoted(Depth = 2)] public static void Bump(this ref DOverDeep recvᴛ, @string arg1ᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DOverDeep, dtpmlib.OverDeep>(ref recvᴛ).Bump(arg1ᴛ);

// Go method set entry for 'DOverDeep.Own()', which OverDeep promotes from an embedded field; DOverDeep is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Own(this DOverDeep recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DOverDeep, dtpmlib.OverDeep>(ref recvᴛ).Own();
partial struct DOverGetter /*global::go.go.dtpmlib_package.OverGetter*/;

// Go method set entry for 'DOverGetter.Get()', which OverGetter promotes from an embedded field; DOverGetter is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Get(this DOverGetter recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DOverGetter, dtpmlib.OverGetter>(ref recvᴛ).Get();

internal static partial void genericEmbeds() {
    DOverCell a = new(nil);
    DOverHidden b = new(nil);
    DOverPointer c = new(nil);
    DOverDeep d = new(nil);
    d.Bump("x");
    var evalᴛ1 = d.Own();
    fmt.Printf("%T %T %T %T %s\n"u8, a, b, c, d, evalᴛ1);

    var e = (DOverGetter)dtpmlib.NewOverGetter();
    var get = ((Func<DOverGetter, nint>)(main_package.Get));
    fmt.Println(e.Get(), get(e));
}

partial interface hider {
    @string Hid();
}

internal static partial void hiddenInterfaces() {
    ref var h = ref heap<dtpmlib.Holder>(dtpmlib.NewHolder("h"), out var Ꮡh);
    var evalᴛ1 = dtpmlib.NewFailure("failed");
    ref var a = ref heap<DHolder>(out var Ꮡa);
    a = new DHolder(new holder(h));
    var b = new DPointerHolder(new pointerHolder(Ꮡh, 1));
    var c = new DFailure(new failure(evalᴛ1));
    var (d, e) = (new DWrapped(new wrapped(dtpmlib.NewWrapped("w"))), new DShown(new shown(dtpmlib.NewShown("s"))));
    var (f, g) = (new DTwice(new twice(new holder(h))), (DDirect)h);
    fmt.Println(a.Holder.Hid(), b.Holder.Value.Hid(), b.n, c.Failure.Error(), d.Wrapped.Hid(), e.Label(), f.holder.Holder.Hid(), g.Hid());

    error err = c;
    foreach (var (_, v) in range(slice<any>([a, b, d, f, g, Ꮡa]))) {
        var (found, ok) = v._<hider>(ᐧ);
        fmt.Print(ok, " ", found.Hid(), ", ");
    }
    fmt.Println(err);

    var value = builtin.nonnilEmbed(a.Holder, "hidden").Hid;
    var expression = ((Func<DTwice, @string>)(main_package.Hid));
    fmt.Println(value(), expression(f));
}

internal static partial void main() {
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

    hiddenInterfaces();
    genericEmbeds();
    embeddedExpressions();
}

} // end main_package
