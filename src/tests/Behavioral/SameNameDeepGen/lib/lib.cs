namespace go.SameNameDeepGen;

using shapes = go.SameNameDeepGen.shapes_package;
using go.SameNameDeepGen;

partial class lib_package {

partial struct rawOpt {
    internal nint hops;
}

partial struct payloadHandler {
    /*embed*/ public go.SameNameDeepGen.shapes_package.PacketConn PacketConn;
    /*embed*/ internal rawOpt rawOpt;
}

partial struct genericOpt {
    internal nint ttl;
}

partial struct PacketConn {
    /*embed*/ internal genericOpt genericOpt;
    /*embed*/ internal payloadHandler payloadHandler;
}

// Go method set entry for the promoted 'ΔPacketConn.LocalAddr()' - selected through an interface embedded
// below a struct embed of PacketConn; the struct or a shallower embed supplies its other methods.
internal static @string LocalAddr⁔(/*this*/ PacketConn recvᴛ) => recvᴛ.ΔPacketConn.LocalAddr();

// Go method set entry for the promoted 'ΔPacketConn.Network()' - selected through an interface embedded
// below a struct embed of PacketConn; the struct or a shallower embed supplies its other methods.
internal static @string Network⁔(/*this*/ PacketConn recvᴛ) => recvᴛ.ΔPacketConn.Network();

public static ж<PacketConn> NewPacketConn(shapes.PacketConn c) {
    return Ꮡ(new PacketConn(new genericOpt(64), new payloadHandler(c, new rawOpt(7))));
}

partial struct inner {
    /*embed*/ public go.SameNameDeepGen.shapes_package.Addrer Addrer;
}

partial struct Wrapper {
    /*embed*/ internal inner inner;
}

public static ж<Wrapper> NewWrapper(shapes.Addrer a) { return Ꮡ(new Wrapper(new inner(a))); }

public static partial @string LocalOf(ж<Wrapper> Ꮡw) {
    ref var w = ref Ꮡw.DerefOrNull();

    return w.LocalAddr();
}

partial struct handler {
    /*embed*/ public go.SameNameDeepGen.shapes_package.Addrer Addrer;
}

partial struct Dual {
    /*embed*/ internal handler handler;
}

// Go method set entry for the promoted 'Addrer.LocalAddr()' - selected through an interface embedded
// below a struct embed of Dual; the struct or a shallower embed supplies its other methods.
internal static @string LocalAddr⁔(/*this*/ Dual recvᴛ) => recvᴛ.Addrer.LocalAddr();

internal static @string Name⁔(/*this*/ Dual d) { return "dual"; }

public static ж<Dual> NewDual(shapes.Addrer a) { return Ꮡ(new Dual(new handler(a))); }

public static shapes.Addrer AsAddrer(ж<Dual> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    return d;
}

partial struct Shallow {
    /*embed*/ public go.SameNameDeepGen.shapes_package.Addrer Addrer;
}

} // end lib_package
