namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static readonly ж<Δsync.WaitGroup> Ꮡwg = new StaticBox<Δsync.WaitGroup>(default(Δsync.WaitGroup));
internal static ref Δsync.WaitGroup wg => ref ((StaticBox<Δsync.WaitGroup>)Ꮡwg).ValueSlot;

partial struct conn {
    internal @string name;
}

internal static (bool, error) send(this ж<conn> Ꮡc, @string name, slice<byte> payload) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("send", c.name, name, payload == nil, len(payload));
    return (true, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void slots(this conn c, map<@string, nint> m, error e, Func<nint> f, channel<nint> ch) { GoFrame ᒐ = default; try {
    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("slots", c.name, m == nil, e == nil, f == nil, ch == nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint count(slice<@string> s, map<nint, bool> m, error e) { GoFrame ᒐ = default; try {
    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("count", s == nil, m == nil, e == nil);
    return len(s) + len(m);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct MyMap /*map[@string, nint]*/;

internal static nint raw(@unsafe.Pointer p, MyMap m) { GoFrame ᒐ = default; try {
    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("raw", p == nil, m == nil);
    return len(m);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error ptr(ж<nint> p, nint tag) { GoFrame ᒐ = default; try {
    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("ptr", p == nil, tag);
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void group(this ж<conn> Ꮡc, slice<byte> s, error e) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    defer(Ꮡwg.Done, ref ᒐ);
    fmt.Println("group", c.name, s == nil, e == nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawn() {
    var a = Ꮡ(new conn("a"));
    ref var b = ref heap<conn>(new conn("b"), out var Ꮡb);

    Ꮡwg.Add(1);
    var aʗ1 = a;
    goǃ(ᴛ1 => aʗ1.send("hello", ᴛ1), (slice<byte>)(default));
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    var bʗ1 = b;
    goǃ((ᴛ1, ᴛ2, ᴛ3, ᴛ4) => bʗ1.slots(ᴛ1, ᴛ2, ᴛ3, ᴛ4), (map<@string, nint>)(default), (error)(default), (Func<nint>)(default), (channel<nint>)(default));
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    goǃ((ᴛ1, ᴛ2, ᴛ3) => count(ᴛ1, ᴛ2, ᴛ3), (slice<@string>)(default), (map<nint, bool>)(default), (error)(default));
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    goǃ((ᴛ1, ᴛ2) => raw(ᴛ1, ᴛ2), (@unsafe.Pointer)(nil), (MyMap)(default));
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    goǃ(ᴛ1 => ptr(ᴛ1, 1), nil);
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    var aʗ2 = a;
    goǃ(aʗ2.group, (slice<byte>)(default), (error)(default));
    Ꮡwg.Wait();
}

internal static void deferred() { GoFrame ᒐ = default; try {
    var a = Ꮡ(new conn("da"));
    ref var b = ref heap<conn>(new conn("db"), out var Ꮡb);

    Ꮡwg.Add(6);
    var aʗ1 = a;
    defer(aʗ1.group, (slice<byte>)(default), (error)(default), ref ᒐ);
    defer(ᴛ1 => ptr(ᴛ1, 2), nil, ref ᒐ);
    defer(raw, (@unsafe.Pointer)(nil), (MyMap)(default), ref ᒐ);
    defer(count, (slice<@string>)(default), (map<nint, bool>)(default), (error)(default), ref ᒐ);
    var bʗ1 = b;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.slots(ᴛ1, ᴛ2, ᴛ3, ᴛ4), bʗ1, (map<@string, nint>)(default), (error)(default), (Func<nint>)(default), (channel<nint>)(default), ref ᒐ);
    var aʗ2 = a;
    defer(aʗ2.send, (@string)"world", (slice<byte>)(default), ref ᒐ);
    fmt.Println("deferred body");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    spawn();
    deferred();
    Ꮡwg.Wait();
    fmt.Println("done");
}

} // end main_package
