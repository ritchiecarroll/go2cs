namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface key {
    slice<byte> Bytes();
    @string Seal(@string text);
}

partial interface keyHolder<E> 
    /* where E : key (not a C# clause: a pointer does not implement key) */{
    @string ID();
    E Key();
}

internal static partial void roundTrip<E, D, EΔkey, DΔkeyHolder>(Func<(D, error)> generate, Func<slice<byte>, (E, error)> parse)
    where EΔkey : struct, keyΔshape<E>
    where DΔkeyHolder : struct, keyHolderΔshape<D, E>
{
    var (d, err) = generate();
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    (var e, err) = parse(EΔkey.Bytes(DΔkeyHolder.Key(d)));
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    fmt.Println(DΔkeyHolder.ID(d), EΔkey.Seal(DΔkeyHolder.Key(d), "held"), EΔkey.Seal(e, "parsed"), (@string)EΔkey.Bytes(e));
}

partial struct smallKey {
    internal slice<byte> b;
}

internal static slice<byte> Bytes(this ref smallKey k) { return k.b; }
internal static @string Seal(this ref smallKey k, @string text) { return "small "u8 + text + " "u8 + ((@string)k.b); }

partial struct smallHolder {
    internal smallKey k;
}

internal static @string ID(this ref smallHolder h) { return "smallHolder"; }
internal static ж<smallKey> Key(this ж<smallHolder> Ꮡh) { return Ꮡh.Ꮡk; }

partial struct largeKey {
    internal slice<byte> b;
}

internal static slice<byte> Bytes(this ref largeKey k) { return k.b; }
internal static @string Seal(this ref largeKey k, @string text) { return "large "u8 + text + " "u8 + ((@string)k.b); }

partial struct largeHolder {
    internal largeKey k;
}

internal static @string ID(this ref largeHolder h) { return "largeHolder"; }
internal static ж<largeKey> Key(this ж<largeHolder> Ꮡh) { return Ꮡh.Ꮡk; }

internal static (ж<smallHolder>, error) newSmall() { return (Ꮡ(new smallHolder(new smallKey(slice<byte>("s1"u8)))), default); }
internal static (ж<smallKey>, error) parseSmall(slice<byte> b) { return (Ꮡ(new smallKey(append(b, (byte)'+'))), default); }
internal static (ж<largeHolder>, error) newLarge() { return (Ꮡ(new largeHolder(new largeKey(slice<byte>("l1"u8)))), default); }
internal static (ж<largeKey>, error) parseLarge(slice<byte> b) { return (Ꮡ(new largeKey(append(b, (byte)'*'))), default); }

internal static void siblings() {
    roundTrip<ж<smallKey>, ж<smallHolder>, smallKeyжkeyΔshape, smallHolderжkeyHolderΔshape>(newSmall, parseSmall);
    roundTrip<ж<largeKey>, ж<largeHolder>, largeKeyжkeyΔshape, largeHolderжkeyHolderΔshape>(newLarge, parseLarge);
}

} // end main_package
