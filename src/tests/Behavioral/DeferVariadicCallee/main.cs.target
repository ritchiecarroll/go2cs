namespace go;

using fmt = fmt_package;
using ꓸꓸꓸbyte = variadic<byte>;
using ꓸꓸꓸfloat32 = variadic<float32>;
using ꓸꓸꓸint64 = variadic<int64>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸsize = variadic<main_package.size>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static slice<@string> order;

internal static void note(params ꓸꓸꓸstring tagsʗp) {
    var tags = tagsʗp.sslice();

    if (len(tags) == 0) {
        order = append(order, (@string)"note()");
        return;
    }
    foreach (var (_, t) in range(tags)) {
        order = append(order, "note("u8 + t + ")"u8);
    }
}

partial struct counter {
    internal nint n;
}

internal static void bump(this ref counter c, params ꓸꓸꓸnint deltasʗp) {
    var deltas = deltasʗp.sslice();

    if (len(deltas) == 0) {
        c.n++;
        return;
    }
    foreach (var (_, d) in range(deltas)) {
        c.n += d;
    }
}

internal static ж<counter> run() { GoFrame ᒐ = default; try {
    var c = Ꮡ(new counter());
    defer(() => note(), ref ᒐ);
    defer(() => note("a", "b"), ref ᒐ);
    var cʗ1 = c;
    defer(() => cʗ1.bump(), ref ᒐ);
    var cʗ2 = c;
    defer(() => cʗ2.bump(2, 3), ref ᒐ);
    order = append(order, (@string)"body");
    return c;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static channel<EmptyStruct> defaultDone = new channel<EmptyStruct>(0);

internal static void signalDone(params variadic<channel<EmptyStruct>> chansʗp) {
    var chans = chansʗp.sslice();

    if (len(chans) == 0) {
        close(defaultDone);
        return;
    }
    foreach (var (_, ch) in range(chans)) {
        close(ch);
    }
}

partial struct size /*num:nint*/;

partial struct tag {
    internal nint n;
}

internal static void bytes(this tag t, params ꓸꓸꓸbyte vʗp) {
    var v = vʗp.slice();

    fmt.Println("bytes", t.n, v);
}

internal static void sizes(this tag t, @string s, params ꓸꓸꓸsize vʗp) {
    var v = vʗp.slice();

    fmt.Println("sizes", t.n, s, v);
}

internal static void mixed(this tag t, uint16 a, params ꓸꓸꓸfloat32 vʗp) {
    var v = vʗp.slice();

    fmt.Println("mixed", t.n, a, v);
}

internal static void send(this tag t, channel/*<-*/<nint> c, params ꓸꓸꓸint64 vʗp) {
    var v = vʗp.sslice();

    c.ᐸꟷ(len(v) + (nint)v[len(v) - 1] + t.n);
}

internal static UntypedInt nine => 9;

internal static partial void constants() { GoFrame ᒐ = default; try {
    ref var t = ref heap<tag>(new tag(1), out var Ꮡt);
    var tʗ1 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.bytes(ᴛ1, ᴛ2, ᴛ3), tʗ1, (byte)7, (byte)((rune)'x'), (byte)(nine), ref ᒐ);
    var tʗ2 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.sizes(ᴛ1, ᴛ2, ᴛ3, ᴛ4), tʗ2, (@string)"s", 1, (nint)nine, (size)tʗ2.n, ref ᒐ);
    var tʗ3 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.mixed(ᴛ1, ᴛ2, ᴛ3, ᴛ4), tʗ3, (uint16)1, (float32)2F, (float32)0.5F, (float32)(nine), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.bytes(ᴛ1), (~(Ꮡt)), (byte)3, ref ᒐ);
    defer(ᴛ0 => ᴛ0.bytes(), Ꮡt.Value, ref ᒐ);
    t.n++;
    var c = new channel<nint>(0);
    goǃ((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.send(ᴛ1, ᴛ2, ᴛ3, ᴛ4), Ꮡt.Value, c.AsSendOnly(), (int64)1, 8589934592L, (int64)(nine));
    fmt.Println("sent", ᐸꟷ(c));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    constants();
    var c = run();
    foreach (var (_, s) in range(order)) {
        fmt.Println(s);
    }
    fmt.Println("counter:", c.n);

    goǃ(() => signalDone());
    ᐸꟷ(defaultDone);
    fmt.Println("go variadic zero-arg done");

    var ch = new channel<EmptyStruct>(0);
    goǃ(ᴛ1 => signalDone(ᴛ1), ch);
    ᐸꟷ(ch);
    fmt.Println("go variadic with-arg done");
}

} // end main_package
