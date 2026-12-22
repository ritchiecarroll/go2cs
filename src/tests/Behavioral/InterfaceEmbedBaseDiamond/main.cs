namespace go;

using fmt = fmt_package;
using hash = hash_package;
using Δio = io_package;

partial class main_package {

partial interface ShakeHash :
    hash.Hash,
    Δio.Reader,
    hash.XOF
{
    ShakeHash Clone();
    new nint BlockSize();
    new void Reset();
}

partial struct shake {
    internal nint resets;
    internal slice<byte> buf;
}

internal static (nint, error) Write(this ref shake s, slice<byte> p) {
    s.buf = appendꓸꓸꓸ(s.buf, p);
    return (len(p), default);
}

internal static (nint, error) Read(this ref shake s, slice<byte> p) {
    foreach (var i in range(len(p))) {
        p[i] = (byte)(len(s.buf) + i);
    }
    return (len(p), default);
}

internal static slice<byte> Sum(this ref shake s, slice<byte> b) { return append(b, (byte)len(s.buf)); }

internal static void Reset(this ref shake s) {
    s.buf = default;
    s.resets++;
}

internal static nint Size(this ref shake s) { return 1; }
internal static nint BlockSize(this ref shake s) { return 136; }

internal static ShakeHash Clone(this ref shake s) {
    ref var c = ref heap<shake>(s, out var Ꮡc);
    c.buf = appendꓸꓸꓸ(slice<byte>(default), s.buf);
    return new shakeжShakeHash(Ꮡc);
}

internal static partial void main() {
    ShakeHash h = new shakeжShakeHash(Ꮡ(new shake()));
    h.Write(slice<byte>("abc"u8));
    fmt.Println(h.BlockSize(), h.Size(), h.Sum(default));
    h.Reset();
    fmt.Println(h.Sum(default));

    hash.XOF x = h;
    x.Write(slice<byte>("de"u8));
    fmt.Println(x.BlockSize());
    var p = new slice<byte>(3);
    x.Read(p);
    fmt.Println(p);
    x.Reset();

    hash.Hash hh = h;
    hh.Write(slice<byte>("f"u8));
    fmt.Println(hh.BlockSize(), hh.Sum(default));
    hh.Reset();

    var (u, ok) = ((any)h)._<hash.XOF>(ᐧ); if (ok) {
        fmt.Println("upgrade", u.BlockSize());
    }

    var c = h.Clone();
    c.Write(slice<byte>("z"u8));
    fmt.Println(c.Sum(default), h.Sum(default), h._<ж<shake>>().resets);
}

} // end main_package
