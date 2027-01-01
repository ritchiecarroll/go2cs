global using LocalAlias = go.main_package.LocalPanel;

namespace go;

using fmt = fmt_package;
using dtpmlib = global::go.go.dtpmlib_package;
using System.Runtime.CompilerServices;
using global::go.go;

partial class main_package {

partial struct LocalPanel /*global::go.go.dtpmlib_package.Panel*/;

// Go method set entry for 'LocalPanel.Read()', which Panel promotes from an embedded field; LocalPanel is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Read(this LocalPanel recvᴛ, nint step) => global::System.Runtime.CompilerServices.Unsafe.As<LocalPanel, dtpmlib.Panel>(ref recvᴛ).Dial.Read(step);

// Go method set entry for 'LocalPanel.Turn()', which Panel promotes from an embedded field; LocalPanel is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Turn(this ref LocalPanel recvᴛ, nint by) => global::System.Runtime.CompilerServices.Unsafe.As<LocalPanel, dtpmlib.Panel>(ref recvᴛ).Dial.Turn(by);

partial struct LocalPointer /*global::go.go.dtpmlib_package.PanelPointer*/;

// Go method set entry for 'LocalPointer.Read()', which PanelPointer promotes from an embedded field; LocalPointer is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Read(this LocalPointer recvᴛ, nint step) => global::System.Runtime.CompilerServices.Unsafe.As<LocalPointer, dtpmlib.PanelPointer>(ref recvᴛ).Dial.Value.Read(step);

// Go method set entry for 'LocalPointer.Turn()', which PanelPointer promotes from an embedded field; LocalPointer is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Turn(this LocalPointer recvᴛ, nint by) => global::System.Runtime.CompilerServices.Unsafe.As<LocalPointer, dtpmlib.PanelPointer>(ref recvᴛ).Dial.Value.Turn(by);

partial struct LocalHidden /*global::go.go.dtpmlib_package.HiddenPanel*/;

// Go method set entry for 'LocalHidden.Bump()', which HiddenPanel promotes from an embedded field; LocalHidden is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Bump(this ref LocalHidden recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<LocalHidden, dtpmlib.HiddenPanel>(ref recvᴛ).Bump(s);

// Go method set entry for 'LocalHidden.Count()', which HiddenPanel promotes from an embedded field; LocalHidden is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Count(this LocalHidden recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<LocalHidden, dtpmlib.HiddenPanel>(ref recvᴛ).Count();

// Go method set entry for 'LocalHidden.Name()', which HiddenPanel promotes from an embedded field; LocalHidden is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Name(this ref LocalHidden recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<LocalHidden, dtpmlib.HiddenPanel>(ref recvᴛ).Name();

partial struct LocalCell /*global::go.go.dtpmlib_package.CellPanel*/;

// Go method set entry for 'LocalCell.Held()', which CellPanel promotes from an embedded field; LocalCell is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Held(this LocalCell recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<LocalCell, dtpmlib.CellPanel>(ref recvᴛ).Knob.Held();

// Go method set entry for 'LocalCell.Hold()', which CellPanel promotes from an embedded field; LocalCell is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Hold(this ref LocalCell recvᴛ, @string v) => global::System.Runtime.CompilerServices.Unsafe.As<LocalCell, dtpmlib.CellPanel>(ref recvᴛ).Knob.Hold(v);

partial struct LocalGeneric /*global::go.go.dtpmlib_package.GenericPanel<nint>*/;

// Go method set entry for 'LocalGeneric.Held()', which GenericPanel promotes from an embedded field; LocalGeneric is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Held(this LocalGeneric recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<LocalGeneric, dtpmlib.GenericPanel<nint>>(ref recvᴛ).Knob.Held();

// Go method set entry for 'LocalGeneric.Hold()', which GenericPanel promotes from an embedded field; LocalGeneric is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Hold(this ref LocalGeneric recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<LocalGeneric, dtpmlib.GenericPanel<nint>>(ref recvᴛ).Knob.Hold(v);

partial struct LocalTwice /*LocalPanel*/;

// Go method set entry for 'LocalTwice.Read()', which LocalPanel promotes from an embedded field; LocalTwice is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Read(this LocalTwice recvᴛ, nint step) => global::System.Runtime.CompilerServices.Unsafe.As<LocalTwice, LocalPanel>(ref recvᴛ).Dial.Read(step);

// Go method set entry for 'LocalTwice.Turn()', which LocalPanel promotes from an embedded field; LocalTwice is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Turn(this ref LocalTwice recvᴛ, nint by) => global::System.Runtime.CompilerServices.Unsafe.As<LocalTwice, LocalPanel>(ref recvᴛ).Dial.Turn(by);

partial struct desk {
    /*embed*/ public LocalPanel LocalPanel;
}

partial struct deskPointer {
    /*embed*/ public ж<LocalPanel> LocalPanel;
}

partial struct deskOfPointer {
    /*embed*/ public LocalPointer LocalPointer;
}

partial struct deskHidden {
    /*embed*/ public LocalHidden LocalHidden;
}

partial struct deskCell {
    /*embed*/ public LocalCell LocalCell;
}

partial struct deskGeneric<T> {
    /*embed*/ public LocalGeneric LocalGeneric;
    public T Extra;
}

partial struct deskTwice {
    /*embed*/ public LocalTwice LocalTwice;
}

partial struct deskAlias {
    /*embed*/ public LocalAlias LocalAlias;
}

partial struct room {
    /*embed*/ internal ж<desk> desk;
}

internal static partial void embeddedExpressions() {
    ref var d = ref heap<desk>(new desk(new LocalPanel(new dtpmlib.Panel(new dtpmlib.Dial(Turns: 2)))), out var Ꮡd);
    var read = ((Func<desk, nint, nint>)((p0, p1) => p0.LocalPanel.Dial.Read(p1)));
    var readPointer = ((Func<ж<desk>, nint, nint>)([GoWrapper("(*desk).Read")] (p0, p1) => builtin.wrapperRecv(p0).Value.LocalPanel.Dial.Read(p1)));
    var turn = ((Func<ж<desk>, nint, nint>)([GoWrapper("(*desk).Turn")] (p0, p1) => builtin.wrapperRecv(p0).of(desk.ᏑLocalPanel).of(LocalPanel.ᏑDial).Turn(p1)));
    var evalᴛ1 = read(d, 10);
    var evalᴛ2 = readPointer(Ꮡd, 10);
    var evalᴛ3 = turn(Ꮡd, 3);
    var evalᴛ4 = read(d, 10);
    fmt.Println("embedded:", evalᴛ1, evalᴛ2, evalᴛ3, d.Turns, evalᴛ4);

    ref var p = ref heap<deskPointer>(new deskPointer(Ꮡ(new LocalPanel(new dtpmlib.Panel(new dtpmlib.Dial(Turns: 4))))), out var Ꮡp);
    fmt.Println(((Func<deskPointer, nint, nint>)((p0, p1) => p0.LocalPanel.Value.Dial.Read(p1)))(p, 10), ((Func<ж<deskPointer>, nint, nint>)([GoWrapper("(*deskPointer).Read")] (p0, p1) => builtin.wrapperRecv(p0).Value.LocalPanel.Value.Dial.Read(p1)))(Ꮡp, 10), ((Func<deskPointer, nint, nint>)([GoWrapper("deskPointer.Turn")] (p0, p1) => p0.LocalPanel.of(LocalPanel.ᏑDial).Turn(p1)))(p, 1), p.Turns);

    ref var q = ref heap<deskOfPointer>(new deskOfPointer(new LocalPointer(new dtpmlib.PanelPointer(Ꮡ(new dtpmlib.Dial(Turns: 6))))), out var Ꮡq);
    fmt.Println(((Func<deskOfPointer, nint, nint>)((p0, p1) => p0.LocalPointer.Dial.Value.Read(p1)))(q, 10), ((Func<ж<deskOfPointer>, nint, nint>)([GoWrapper("(*deskOfPointer).Read")] (p0, p1) => builtin.wrapperRecv(p0).Value.LocalPointer.Dial.Value.Read(p1)))(Ꮡq, 10), ((Func<deskOfPointer, nint, nint>)([GoWrapper("deskOfPointer.Turn")] (p0, p1) => p0.LocalPointer.Dial.Turn(p1)))(q, 1), q.Turns);

    ref var h = ref heap(new deskHidden(), out var Ꮡh);
    ((Action<ж<deskHidden>, @string>)([GoWrapper("(*deskHidden).Bump")] (p0, p1) => builtin.wrapperRecv(p0).of(deskHidden.ᏑLocalHidden).Bump(p1)))(Ꮡh, "hidden");
    fmt.Println(((Func<deskHidden, nint>)((p0) => p0.LocalHidden.Count()))(h), ((Func<ж<deskHidden>, nint>)([GoWrapper("(*deskHidden).Count")] (p0) => builtin.wrapperRecv(p0).Value.LocalHidden.Count()))(Ꮡh));

    ref var c = ref heap(new deskCell(), out var Ꮡc);
    ((Action<ж<deskCell>, @string>)([GoWrapper("(*deskCell).Hold")] (p0, p1) => builtin.wrapperRecv(p0).of(deskCell.ᏑLocalCell).of(LocalCell.ᏑKnob).Hold(p1)))(Ꮡc, "cell");
    fmt.Println(((Func<deskCell, @string>)((p0) => p0.LocalCell.Knob.Held()))(c), ((Func<ж<deskCell>, @string>)([GoWrapper("(*deskCell).Held")] (p0) => builtin.wrapperRecv(p0).Value.LocalCell.Knob.Held()))(Ꮡc));

    ref var g = ref heap(new deskGeneric<@string>(), out var Ꮡg);
    ((Action<ж<deskGeneric<@string>>, nint>)([GoWrapper("(*deskGeneric[...]).Hold")] (p0, p1) => builtin.wrapperRecv(p0).of(deskGeneric<@string>.ᏑLocalGeneric).of(LocalGeneric.ᏑKnob).Hold(p1)))(Ꮡg, 7);
    fmt.Println(((Func<deskGeneric<@string>, nint>)((p0) => p0.LocalGeneric.Knob.Held()))(g), ((Func<ж<deskGeneric<@string>>, nint>)([GoWrapper("(*deskGeneric[...]).Held")] (p0) => builtin.wrapperRecv(p0).Value.LocalGeneric.Knob.Held()))(Ꮡg));

    ref var t = ref heap<deskTwice>(out var Ꮡt);
    t = new deskTwice((LocalTwice)d.LocalPanel);
    var a = new deskAlias(d.LocalPanel);
    ref var r = ref heap<room>(out var Ꮡr);
    r = new room(Ꮡd);
    fmt.Println(((Func<deskTwice, nint, nint>)((p0, p1) => p0.LocalTwice.Dial.Read(p1)))(t, 1), ((Func<ж<deskTwice>, nint, nint>)([GoWrapper("(*deskTwice).Read")] (p0, p1) => builtin.wrapperRecv(p0).Value.LocalTwice.Dial.Read(p1)))(Ꮡt, 1), ((Func<deskAlias, nint, nint>)((p0, p1) => p0.LocalAlias.Dial.Read(p1)))(a, 1), ((Func<room, nint, nint>)((p0, p1) => p0.desk.Value.LocalPanel.Dial.Read(p1)))(r, 1), ((Func<ж<room>, nint, nint>)([GoWrapper("(*room).Read")] (p0, p1) => builtin.wrapperRecv(p0).Value.desk.Value.LocalPanel.Dial.Read(p1)))(Ꮡr, 1), ((Func<room, nint, nint>)([GoWrapper("room.Turn")] (p0, p1) => p0.desk.of(desk.ᏑLocalPanel).of(LocalPanel.ᏑDial).Turn(p1)))(r, 1), d.Turns);

    var readPointerʗ1 = readPointer;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeddedExpressions.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("embeddedExpressions.func1.1")] () => {
            fmt.Println("nil:", recover() != nil);
        }, ref ᒐ);
        readPointerʗ1(nil, 1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    foreach (var (_, f) in range(new Func<desk, nint, nint>[]{((Func<desk, nint, nint>)((p0, p1) => p0.LocalPanel.Dial.Read(p1))), [GoFunc("embeddedExpressions.func2")] (desk dΔ1, nint n) => -n}.slice())) {
        fmt.Print(f(d, 2), " ");
    }
    fmt.Println();
}

} // end main_package
