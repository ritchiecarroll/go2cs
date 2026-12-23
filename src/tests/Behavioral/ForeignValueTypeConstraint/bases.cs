namespace go;

using fmt = fmt_package;
using Δio = io_package;
using fs = go.io.fs_package;
using hand = ForeignValueTypeConstraint.lib.hand_package;
using named = ForeignValueTypeConstraint.lib.named_package;
using ForeignValueTypeConstraint.lib;
using go.io;

partial class main_package {

partial struct memory {
    internal @string text;
}

internal static (nint, error) Read(this ref memory m, slice<byte> b) { return (copy(b, m.text), Δio.EOF); }

internal static error Close(this ref memory m) { return default; }

internal static (fs.FileInfo, error) Stat(this ref memory m) { return (default, fs.ErrInvalid); }

internal static void based() {
    fs.File f = new memoryжFile(Ꮡ(new memory("file")));
    later l = new memoryжlater(Ꮡ(new memory("later")));
    Δio.ReadCloser c = new memoryжReadCloser(Ꮡ(new memory("closer")));
    fmt.Println(named.Read(f), named.Read(l), named.Read(c));
    fmt.Println(hand.Renamed((small)1), hand.Renamed((fmt.Stringer)((small)2)), hand.Nested((small)3));
    fmt.Println(hand.Big((small)4), hand.Big<hand.big>(textᴠbig.ᐧFrom(((text)((small)5)))));
    var n = hand.BigAs((small)6);
    fmt.Println(n, AreEqual(n, ((named.Namer)((small)6))), hand.BigAs<hand.big>(textᴠbig.ᐧFrom(((text)default))) == nil);
}

partial interface later :
    Δio.Closer,
    Δio.Reader
{
}

} // end main_package
