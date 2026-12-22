namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface key {
    slice<byte> Bytes();
    @string Seal(@string text);
}

partial interface keyHolder<E> 
    where E : key{
    @string ID();
    E Key();
}

internal static partial void roundTrip<E, D>(Func<(D, error)> generate, Func<slice<byte>, (E, error)> parse)
    where E : key
    where D : keyHolder<E>
{
    var (d, err) = generate();
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    (var e, err) = parse(d.Key().Bytes());
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    fmt.Println(d.ID(), d.Key().Seal("held"), e.Seal("parsed"), (@string)e.Bytes());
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
    roundTrip<key, keyHolder<key>>(builtin.widenResult<ж<smallHolder>, keyHolder<key>>(newSmall, elemᴛ0 => new smallHolderжkeyHolder(elemᴛ0)), builtin.widen<slice<byte>, ж<smallKey>, key>(parseSmall, elemᴛ1 => new smallKeyжkey(elemᴛ1)));
    roundTrip<key, keyHolder<key>>(builtin.widenResult<ж<largeHolder>, keyHolder<key>>(newLarge, elemᴛ0 => new largeHolderжkeyHolder(elemᴛ0)), builtin.widen<slice<byte>, ж<largeKey>, key>(parseLarge, elemᴛ1 => new largeKeyжkey(elemᴛ1)));
}

} // end main_package
