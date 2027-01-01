namespace go;

using fmt = fmt_package;
using codec = PromotedThroughHiddenEmbed.codec_package;
using PromotedThroughHiddenEmbed;

partial class main_package {

partial struct panel {
    /*embed*/ public PromotedThroughHiddenEmbed.codec_package.Gauge Gauge;
    internal nint id;
}

partial struct desk {
    /*embed*/ internal panel panel;
}

partial struct clock {
    /*embed*/ public ж<PromotedThroughHiddenEmbed.codec_package.Dial> Dial;
}

partial struct rack<T> {
    /*embed*/ public PromotedThroughHiddenEmbed.codec_package.Dial Dial;
    internal T v;
}

partial struct local /*global::go.PromotedThroughHiddenEmbed.codec_package.Gauge*/;

// Go method set entry for 'local.Both()', which Gauge promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, @string) Both(this local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<local, codec.Gauge>(ref recvᴛ).Both();

// Go method set entry for 'local.Counter()', which Gauge promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static Func<nint> Counter(this ж<local> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<local, codec.Gauge>().Counter();

// Go method set entry for 'local.Read()', which Gauge promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Read(this local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<local, codec.Gauge>(ref recvᴛ).Read();

// Go method set entry for 'local.Reset()', which Gauge promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Reset(this local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<local, codec.Gauge>(ref recvᴛ).Reset();

// Go method set entry for 'local.Turn()', which Gauge promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Turn(this local recvᴛ, nint d) => global::System.Runtime.CompilerServices.Unsafe.As<local, codec.Gauge>(ref recvᴛ).Turn(d);

internal static partial nint turned(Func<panel, nint, nint> f, panel p) { return f(p, 1); }

internal static nint rackTurn<T>(rack<T> r) { return ((Func<rack<T>, nint, nint>)([GoWrapper("rack[...].Turn")] (p0, p1) => p0.Dial.Turn(p1)))(r, 7); }

internal static partial void expressions() { GoFrame ᒐ = default; try {
    ref var p = ref heap<panel>(new panel(codec.NewGauge(10), 1), out var Ꮡp);
    fmt.Println(((Func<panel, nint, nint>)([GoWrapper("panel.Turn")] (p0, p1) => p0.Gauge.Turn(p1)))(p, 1), ((Func<panel, nint>)((p0) => p0.Gauge.Read()))(p), ((Func<ж<panel>, nint, nint>)([GoWrapper("(*panel).Turn")] (p0, p1) => builtin.wrapperRecv(p0).of(panel.ᏑGauge).Turn(p1)))(Ꮡp, 1), ((Func<ж<panel>, nint>)([GoWrapper("(*panel).Read")] (p0) => builtin.wrapperRecv(p0).Value.Gauge.Read()))(Ꮡp));
    ref var d = ref heap<desk>(new desk(new panel(codec.NewGauge(20), 2)), out var Ꮡd);
    fmt.Println(((Func<desk, nint, nint>)([GoWrapper("desk.Turn")] (p0, p1) => p0.panel.Gauge.Turn(p1)))(d, 1), ((Func<desk, nint>)((p0) => p0.panel.Gauge.Read()))(d), ((Func<ж<desk>, nint, nint>)([GoWrapper("(*desk).Turn")] (p0, p1) => builtin.wrapperRecv(p0).of(desk.Ꮡpanel).of(panel.ᏑGauge).Turn(p1)))(Ꮡd, 1), ((Func<ж<desk>, nint>)([GoWrapper("(*desk).Read")] (p0) => builtin.wrapperRecv(p0).Value.panel.Gauge.Read()))(Ꮡd));
    ref var dial = ref heap<codec.Dial>(codec.NewDial(30), out var Ꮡdial);
    ref var c = ref heap<clock>(new clock(Ꮡdial), out var Ꮡc);
    fmt.Println(((Func<clock, nint, nint>)([GoWrapper("clock.Turn")] (p0, p1) => p0.Dial.Turn(p1)))(c, 1), ((Func<clock, nint>)((p0) => p0.Dial.Value.Read()))(c), ((Func<ж<clock>, nint, nint>)([GoWrapper("(*clock).Turn")] (p0, p1) => builtin.wrapperRecv(p0).Value.Dial.Turn(p1)))(Ꮡc, 1), ((Func<ж<clock>, nint>)([GoWrapper("(*clock).Read")] (p0) => builtin.wrapperRecv(p0).Value.Dial.Value.Read()))(Ꮡc));
    ref var r = ref heap<rack<@string>>(new rack<@string>(codec.NewDial(40), "r"), out var Ꮡr);
    fmt.Println(((Func<rack<@string>, nint, nint>)([GoWrapper("rack[...].Turn")] (p0, p1) => p0.Dial.Turn(p1)))(r, 1), ((Func<rack<@string>, nint>)((p0) => p0.Dial.Read()))(r), ((Func<ж<rack<@string>>, nint, nint>)([GoWrapper("(*rack[...]).Turn")] (p0, p1) => builtin.wrapperRecv(p0).of(rack<@string>.ᏑDial).Turn(p1)))(Ꮡr, 1), rackTurn(r));
    ref var l = ref heap<local>((local)codec.NewGauge(50), out var Ꮡl);
    fmt.Println(((Func<local, nint, nint>)(main_package.Turn))(l, 1), ((Func<ж<local>, nint, nint>)([GoWrapper("(*local).Turn")] (p0, p1) => main_package.Turn(builtin.wrapperRecv(p0).Value, p1)))(Ꮡl, 1));
    fmt.Println(((Func<codec.Gauge, nint, nint>)([GoWrapper("Gauge.Turn", "PromotedThroughHiddenEmbed/codec")] (p0, p1) => p0.Turn(p1)))(p.Gauge, 1), ((Func<codec.Dial, nint, nint>)([GoWrapper("Dial.Turn", "PromotedThroughHiddenEmbed/codec")] (p0, p1) => p0.Turn(p1)))(dial, 1), ((Func<ж<codec.Dial>, nint, nint>)(global::go.PromotedThroughHiddenEmbed.codecᴛDialᴛpkg.Turn))(Ꮡdial, 1));

    var turn = ((Func<panel, nint, nint>)([GoWrapper("panel.Turn")] (p0, p1) => p0.Gauge.Turn(p1)));
    var both = ((Func<desk, (nint, @string)>)([GoWrapper("desk.Both")] (p0) => p0.panel.Gauge.Both()));
    var reset = ((Action<panel>)([GoWrapper("panel.Reset")] (p0) => p0.Gauge.Reset()));
    var counter = ((Func<desk, Func<nint>>)([GoWrapper("desk.Counter")] (p0) => p0.panel.Gauge.Counter()));
    fmt.Println(turn(p, 5), turned(((Func<panel, nint, nint>)([GoWrapper("panel.Turn")] (p0, p1) => p0.Gauge.Turn(p1))), p));
    var (ᴛ1, ᴛ2) = both(d);
    fmt.Println(ᴛ1, ᴛ2);
    var next = counter(d);
    next();
    fmt.Println(next(), d.panel.Gauge.Read());
    reset(p);
    fmt.Println(p.Gauge.Read());

    func([GoFunc("expressions.func1")] () => { GoFrame ᒐ = default; try {
        defer(((Func<panel, nint, nint>)([GoWrapper("panel.Turn")] (p0, p1) => p0.Gauge.Turn(p1))), Ꮡp.Value, (nint)100, ref ᒐ);
        Ꮡp.Value = new panel(codec.NewGauge(60), 3);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    defer([GoFunc("expressions.func2")] () => {
        fmt.Println("empty:", recover() != nil, Ꮡp.Value.Gauge.Read());
    }, ref ᒐ);
    ((Func<panel, nint, nint>)([GoWrapper("panel.Turn")] (p0, p1) => p0.Gauge.Turn(p1)))(new panel(), 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
