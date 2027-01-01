namespace go;

using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;

partial class main_package {

partial interface Reader1 {
    (nint, error) Read(slice<byte> p);
}

partial struct holder {
    public Reader1 R;
}

partial interface Runner {
    @string Run();
}

public delegate @string F();

public static @string Run(this F f) { return "F"; }

internal static bool take(Reader1 l) { return l == nil; }

internal static Reader1 give(Δio.Reader r) { return io_ReaderᴠReader1.ᐧFrom(r); }

internal static partial void main() {
    Δio.Reader r = default;
    Reader1 l = io_ReaderᴠReader1.ᐧFrom(r);
    fmt.Println("var nil:", l == nil);
    l = io_ReaderᴠReader1.ᐧFrom(r);
    fmt.Println("assign nil:", l == nil);
    fmt.Println("conv nil:", io_ReaderᴠReader1.ᐧFrom(r) == nil);
    fmt.Println("arg nil:", take(io_ReaderᴠReader1.ᐧFrom(r)));
    fmt.Println("return nil:", give(r) == nil);
    var h = new holder(R: io_ReaderᴠReader1.ᐧFrom(r));
    fmt.Println("field nil:", h.R == nil);
    var s = slice<Reader1>([io_ReaderᴠReader1.ᐧFrom(r)]);
    fmt.Println("elem nil:", s[0] == nil);

    ж<strings.Reader> sp = default;
    r = new strings_ReaderжReader(sp);
    Reader1 tl = io_ReaderᴠReader1.ᐧFrom(r);
    fmt.Println("typed nil var:", tl == nil);
    tl = io_ReaderᴠReader1.ᐧFrom(r);
    fmt.Println("typed nil assign:", tl == nil);
    fmt.Println("typed nil conv:", io_ReaderᴠReader1.ᐧFrom(r) == nil);
    fmt.Println("typed nil arg:", take(io_ReaderᴠReader1.ᐧFrom(r)));
    fmt.Println("typed nil return:", give(r) == nil);
    var th = new holder(R: io_ReaderᴠReader1.ᐧFrom(r));
    fmt.Println("typed nil field:", th.R == nil);
    var ts = slice<Reader1>([io_ReaderᴠReader1.ᐧFrom(r)]);
    fmt.Println("typed nil elem:", ts[0] == nil);
    var (tp, ok0) = tl._<ж<strings.Reader>>(ᐧ);
    fmt.Println("typed nil assert:", ok0, tp == nil);

    F f = default;
    Runner x = new FᴠRunner(f);
    fmt.Println("func nil:", x == nil);

    var sr = strings.NewReader("abc");
    r = new strings_ReaderжReader(sr);
    l = io_ReaderᴠReader1.ᐧFrom(r);
    fmt.Println("nonnil:", l != nil);
    var back = Reader1ᴠReader.ᐧFrom(l);
    fmt.Println("conv back eq:", AreEqual(back, r));
    Δio.Reader back2 = Reader1ᴠReader.ᐧFrom(l);
    fmt.Println("assign back eq:", AreEqual(back2, r));
    var l2 = io_ReaderᴠReader1.ᐧFrom(back);
    fmt.Println("double eq:", AreEqual(l2, l));
    fmt.Println("iface eq:", AreEqual((any)(l), (any)(r)));

    switch (l.type()) {
    case ж<strings.Reader> v: {
        fmt.Println("switch:", v.Len());
        break;
    }
    default: {
        var v = l;
        fmt.Printf("switch: other %T\n"u8, v);
        break;
    }}
    var (got, ok) = l._<ж<strings.Reader>>(ᐧ);
    fmt.Println("assert concrete:", ok, got == sr);
    (_, ok) = l._<Δio.ByteReader>(ᐧ);
    fmt.Println("assert iface:", ok);
    (_, ok) = back._<Reader1>(ᐧ);
    fmt.Println("assert back:", ok);
    fmt.Printf("%%T: %T %T\n"u8, l, back);

    var buf = new slice<byte>(2);
    var (n, _) = l.Read(buf);
    fmt.Println("read:", n, (@string)(buf.slice(0, n)));
}

} // end main_package
