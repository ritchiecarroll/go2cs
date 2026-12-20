namespace go.SameNameDeepInterfaceEmbed;

using shapes = go.SameNameDeepInterfaceEmbed.shapes_package;
using go.SameNameDeepInterfaceEmbed;

partial class lib_package {

partial struct rawOpt {
    internal nint reads;
}

partial struct payloadHandler {
    /*embed*/ public go.SameNameDeepInterfaceEmbed.shapes_package.PacketConn PacketConn;
    /*embed*/ internal rawOpt rawOpt;
}

internal static bool ok⁔(/*this*/ ж<payloadHandler> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    return Ꮡc != nil && c.PacketConn != nil;
}

partial struct genericOpt {
    internal nint ttl;
}

internal static nint TTL⁔(/*this*/ ref genericOpt o) { return o.ttl; }

partial struct PacketConn {
    /*embed*/ internal genericOpt genericOpt;
    /*embed*/ internal payloadHandler payloadHandler;
}

// Go method set entry for the promoted 'ΔPacketConn.LocalAddr()' - selected through an interface embedded
// below a struct embed of PacketConn; the struct or a shallower embed supplies its other methods.
internal static @string LocalAddr⁔(/*this*/ PacketConn recvᴛ) => recvᴛ.ΔPacketConn.LocalAddr();

// Go method set entry for the promoted 'ΔPacketConn.ReadFrom()' - selected through an interface embedded
// below a struct embed of PacketConn; the struct or a shallower embed supplies its other methods.
internal static (nint, @string, error) ReadFrom⁔(/*this*/ PacketConn recvᴛ, slice<byte> b) => recvᴛ.ΔPacketConn.ReadFrom(b);

public static ж<PacketConn> NewPacketConn(shapes.PacketConn c) {
    return Ꮡ(new PacketConn(new genericOpt(64), new payloadHandler(PacketConn: c)));
}

internal static partial error Close⁔(/*this*/ ж<PacketConn> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (!Ꮡc.ᏑpayloadHandler.ok()) {
        return default;
    }
    return c.payloadHandler.PacketConn.Close();
}

internal static partial @string Network⁔(/*this*/ ж<PacketConn> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (!Ꮡc.ᏑpayloadHandler.ok()) {
        return "invalid";
    }
    return c.payloadHandler.PacketConn.LocalAddr();
}

partial struct Extra {
    internal @string tag;
}

internal static @string Tag⁔(/*this*/ ref Extra e) { return e.tag; }

partial struct Conn {
    /*embed*/ public go.SameNameDeepInterfaceEmbed.shapes_package.Conn ΔConn;
    /*embed*/ public ж<Extra> Extra;
}

public static ж<Conn> NewConn(shapes.Conn c) { return Ꮡ(new Conn(c, Ꮡ(new Extra("dual")))); }

partial struct inner {
    /*embed*/ public go.SameNameDeepInterfaceEmbed.shapes_package.PacketConn PacketConn;
}

partial struct Wrapper {
    /*embed*/ internal inner inner;
}

public static ж<Wrapper> NewWrapper(shapes.PacketConn c) { return Ꮡ(new Wrapper(new inner(c))); }

} // end lib_package
